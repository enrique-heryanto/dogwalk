package review

import (
	"context"
	"errors"
	"math"
	"strings"
)

// defaultPageSize applies when a list request doesn't ask for a page size.
const defaultPageSize = 20

type Repository interface {
	LockBooking(ctx context.Context, bookingID, userID int64) (Booking, error)
	Create(ctx context.Context, n NewReview) (Review, error)
	CreateDogReview(ctx context.Context, n NewDogReview) (DogReview, error)
	MarkReviewed(ctx context.Context, bookingID int64, side Side) error
	HasPendingReview(ctx context.Context, userID int64) (bool, error)
	Summary(ctx context.Context, revieweeID int64, role string) (Summary, error)
	DogSummary(ctx context.Context, dogID int64) (Summary, error)
	ListByReviewee(ctx context.Context, revieweeID int64, role string, before int64, limit int) ([]ListedReview, error)
	ListByDog(ctx context.Context, dogID, before int64, limit int) ([]ListedDogReview, error)
}

// TxRunner runs fn in one transaction; repository calls made with the ctx it
// passes to fn join that transaction.
type TxRunner interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// CreateParams is one side's post-walk review. Dog is the walker's review of
// the booking's dog: required from the walker, refused from the owner.
type CreateParams struct {
	BookingID  int64
	ReviewerID int64
	Rating     int
	Comment    *string
	Dog        *DogReviewParams
}

type DogReviewParams struct {
	Rating  int
	Comment *string
}

// CreateResult is what a submission wrote. DogReview is nil for the owner.
type CreateResult struct {
	Review    Review
	DogReview *DogReview
}

// ListParams is one page of reviews about SubjectID (a user or a dog).
// Before is the previous page's NextCursor; 0 starts from the newest. Limit
// 0 means defaultPageSize.
type ListParams struct {
	SubjectID int64
	Before    int64
	Limit     int
}

// ListUserParams is a page of a user's reviews in one role. Role is
// RevieweeWalker or RevieweePetOwner: an account can act as both, and its
// walker and owner reviews (and their averages) are never mixed.
type ListUserParams struct {
	ListParams
	Role string
}

// Page is one page of reviews plus the subject's overall summary. NextCursor
// is nil on the last page.
type Page[T any] struct {
	Summary    Summary
	Reviews    []T
	NextCursor *int64
}

type Service struct {
	repo Repository
	tx   TxRunner
}

func NewService(repo Repository, tx TxRunner) *Service {
	return &Service{repo: repo, tx: tx}
}

// HasPendingReview reports whether userID has a completed booking they
// haven't reviewed yet (booking.ReviewGate). The error is returned as is;
// booking wraps it.
func (s *Service) HasPendingReview(ctx context.Context, userID int64) (bool, error) {
	return s.repo.HasPendingReview(ctx, userID)
}

// Create submits the caller's review of a completed booking (ST11, ST12).
// The owner reviews the walker; the walker reviews the owner and the dog in
// one go. The booking's flag for the caller's side is set only once every
// row that side owes is written, so it alone tells the review gate the side
// is done.
func (s *Service) Create(ctx context.Context, p CreateParams) (CreateResult, error) {
	var res CreateResult
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		b, err := s.repo.LockBooking(ctx, p.BookingID, p.ReviewerID)
		if err != nil {
			if errors.Is(err, ErrBookingNotFound) {
				return errBookingNotFound()
			}
			return err
		}
		if b.Status != statusCompleted {
			return errBookingNotCompleted()
		}

		// Self-booking is refused at booking time, so the reviewer is
		// exactly one of the two parties. The reviewee is the other one, in
		// the role they had on this booking.
		side, revieweeID, revieweeRole, reviewedAt := SideOwner, b.WalkerID, RevieweeWalker, b.OwnerReviewedAt
		if p.ReviewerID == b.WalkerID {
			side, revieweeID, revieweeRole, reviewedAt = SideWalker, b.OwnerID, RevieweePetOwner, b.WalkerReviewedAt
		}

		// Already-reviewed wins over the dog check: a resubmission is
		// refused for what it is, whatever its body.
		if reviewedAt != nil {
			return errReviewAlreadySubmitted()
		}
		switch {
		case side == SideWalker && p.Dog == nil:
			return errDogReviewRequired()
		case side == SideOwner && p.Dog != nil:
			return errDogReviewNotAllowed()
		}

		if res.Review, err = s.repo.Create(ctx, NewReview{
			BookingID:    b.ID,
			ReviewerID:   p.ReviewerID,
			RevieweeID:   revieweeID,
			RevieweeRole: revieweeRole,
			Rating:       p.Rating,
			Comment:      normalizeComment(p.Comment),
		}); err != nil {
			return err
		}

		if p.Dog != nil {
			dr, err := s.repo.CreateDogReview(ctx, NewDogReview{
				BookingID:  b.ID,
				ReviewerID: p.ReviewerID,
				DogID:      b.DogID,
				Rating:     p.Dog.Rating,
				Comment:    normalizeComment(p.Dog.Comment),
			})
			if err != nil {
				return err
			}
			res.DogReview = &dr
		}

		return s.repo.MarkReviewed(ctx, b.ID, side)
	})
	if err != nil {
		return CreateResult{}, resolve(err, "review_create_failed", "could not submit the review")
	}

	return res, nil
}

// List is one page of the reviews a user received in one role: as a walker
// for the walker preview page, as an owner for a walker weighing a request.
func (s *Service) List(ctx context.Context, p ListUserParams) (Page[ListedReview], error) {
	summary, err := s.repo.Summary(ctx, p.SubjectID, p.Role)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return Page[ListedReview]{}, errUserNotFound()
		}
		return Page[ListedReview]{}, errListFailed(err)
	}

	before, limit := pageBounds(p.ListParams)
	reviews, err := s.repo.ListByReviewee(ctx, p.SubjectID, p.Role, before, limit+1)
	if err != nil {
		return Page[ListedReview]{}, errListFailed(err)
	}

	return newPage(summary, reviews, limit, func(r ListedReview) int64 { return r.ID }), nil
}

// ListDog is one page of a dog's reviews, for the walker weighing an
// incoming request.
func (s *Service) ListDog(ctx context.Context, p ListParams) (Page[ListedDogReview], error) {
	summary, err := s.repo.DogSummary(ctx, p.SubjectID)
	if err != nil {
		if errors.Is(err, ErrDogNotFound) {
			return Page[ListedDogReview]{}, errDogNotFound()
		}
		return Page[ListedDogReview]{}, errListFailed(err)
	}

	before, limit := pageBounds(p)
	reviews, err := s.repo.ListByDog(ctx, p.SubjectID, before, limit+1)
	if err != nil {
		return Page[ListedDogReview]{}, errListFailed(err)
	}

	return newPage(summary, reviews, limit, func(r ListedDogReview) int64 { return r.ID }), nil
}

// pageBounds fills in the defaults for an unset cursor and page size.
func pageBounds(p ListParams) (int64, int) {
	before, limit := p.Before, p.Limit
	if before == 0 {
		before = math.MaxInt64
	}
	if limit == 0 {
		limit = defaultPageSize
	}
	return before, limit
}

// newPage trims rows fetched with one extra past limit: the extra row only
// signals that another page exists, whose cursor is the last kept row's id.
func newPage[T any](summary Summary, rows []T, limit int, id func(T) int64) Page[T] {
	page := Page[T]{Summary: summary, Reviews: rows}
	if len(rows) > limit {
		page.Reviews = rows[:limit]
		next := id(page.Reviews[limit-1])
		page.NextCursor = &next
	}
	return page
}

// normalizeComment trims a comment, treating a blank one as none.
func normalizeComment(c *string) *string {
	if c == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*c)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
