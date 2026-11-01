package review

import "time"

// avatarURLPrefix must match the static mount in internal/app.
const avatarURLPrefix = "/uploads/"

// CreateReviewRequest is the body for POST /bookings/:id/reviews. Dog is the
// walker's review of the booking's dog; whether it must or mustn't be sent
// depends on the caller's side of the booking, which only the service knows,
// so its presence is checked there. Its fields are validated whenever it's
// present.
type CreateReviewRequest struct {
	Rating  int               `json:"rating" binding:"required,min=1,max=5"`
	Comment *string           `json:"comment" binding:"omitempty,max=1000"`
	Dog     *DogReviewRequest `json:"dog"`
}

type DogReviewRequest struct {
	Rating  int     `json:"rating" binding:"required,min=1,max=5"`
	Comment *string `json:"comment" binding:"omitempty,max=1000"`
}

// ListReviewsQuery is the query string of GET /dogs/:id/reviews. Before is
// the next_cursor of the previous page. The json tags only name the fields in
// validation errors.
type ListReviewsQuery struct {
	Limit  int   `form:"limit" json:"limit" binding:"omitempty,min=1,max=50"`
	Before int64 `form:"before" json:"before" binding:"omitempty,gt=0"`
}

// ListUserReviewsQuery is the query string of GET /users/:id/reviews: the
// paging fields plus As, the role whose reviews to list. It's required, since
// an account can be both walker and owner and the two are never mixed. The
// paging fields are repeated rather than embedding ListReviewsQuery, which
// would put the embedded type's name into validation error paths.
type ListUserReviewsQuery struct {
	As     string `form:"as" json:"as" binding:"required,oneof=walker pet-owner"`
	Limit  int    `form:"limit" json:"limit" binding:"omitempty,min=1,max=50"`
	Before int64  `form:"before" json:"before" binding:"omitempty,gt=0"`
}

type ReviewResponse struct {
	ID           int64     `json:"id"`
	BookingID    int64     `json:"booking_id"`
	ReviewerID   int64     `json:"reviewer_id"`
	RevieweeID   int64     `json:"reviewee_id"`
	RevieweeRole string    `json:"reviewee_role"`
	Rating       int       `json:"rating"`
	Comment      *string   `json:"comment"`
	CreatedAt    time.Time `json:"created_at"`
}

func newReviewResponse(r Review) ReviewResponse {
	return ReviewResponse{
		ID:           r.ID,
		BookingID:    r.BookingID,
		ReviewerID:   r.ReviewerID,
		RevieweeID:   r.RevieweeID,
		RevieweeRole: r.RevieweeRole,
		Rating:       r.Rating,
		Comment:      r.Comment,
		CreatedAt:    r.CreatedAt,
	}
}

type DogReviewResponse struct {
	ID         int64     `json:"id"`
	BookingID  int64     `json:"booking_id"`
	ReviewerID int64     `json:"reviewer_id"`
	DogID      int64     `json:"dog_id"`
	Rating     int       `json:"rating"`
	Comment    *string   `json:"comment"`
	CreatedAt  time.Time `json:"created_at"`
}

func newDogReviewResponse(r DogReview) DogReviewResponse {
	return DogReviewResponse{
		ID:         r.ID,
		BookingID:  r.BookingID,
		ReviewerID: r.ReviewerID,
		DogID:      r.DogID,
		Rating:     r.Rating,
		Comment:    r.Comment,
		CreatedAt:  r.CreatedAt,
	}
}

// CreateReviewResponse is POST /bookings/:id/reviews. DogReview is null for
// the owner, who doesn't review the dog.
type CreateReviewResponse struct {
	Review    ReviewResponse     `json:"review"`
	DogReview *DogReviewResponse `json:"dog_review"`
}

func newCreateReviewResponse(res CreateResult) CreateReviewResponse {
	out := CreateReviewResponse{Review: newReviewResponse(res.Review)}
	if res.DogReview != nil {
		dr := newDogReviewResponse(*res.DogReview)
		out.DogReview = &dr
	}
	return out
}

type ReviewerResponse struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
}

func newReviewerResponse(id int64, r Reviewer) ReviewerResponse {
	res := ReviewerResponse{ID: id, Name: r.Name}
	if r.AvatarPath != nil && *r.AvatarPath != "" {
		url := avatarURLPrefix + *r.AvatarPath
		res.AvatarURL = &url
	}
	return res
}

// ListedReviewResponse is a review in a list: the reviewer is expanded so
// the page can show who wrote it, and reviewer_id is folded into it.
type ListedReviewResponse struct {
	ID           int64            `json:"id"`
	BookingID    int64            `json:"booking_id"`
	RevieweeID   int64            `json:"reviewee_id"`
	RevieweeRole string           `json:"reviewee_role"`
	Rating       int              `json:"rating"`
	Comment      *string          `json:"comment"`
	Reviewer     ReviewerResponse `json:"reviewer"`
	CreatedAt    time.Time        `json:"created_at"`
}

type ListedDogReviewResponse struct {
	ID        int64            `json:"id"`
	BookingID int64            `json:"booking_id"`
	DogID     int64            `json:"dog_id"`
	Rating    int              `json:"rating"`
	Comment   *string          `json:"comment"`
	Reviewer  ReviewerResponse `json:"reviewer"`
	CreatedAt time.Time        `json:"created_at"`
}

// SummaryResponse's average_rating is null until there's a review, and
// rounded to one decimal.
type SummaryResponse struct {
	AverageRating *float64 `json:"average_rating"`
	ReviewCount   int      `json:"review_count"`
}

// ListResponse is one page of either list. Reviews is always non-nil so an
// empty page is `"reviews": []`, not null; next_cursor is null on the last
// page.
type ListResponse[T any] struct {
	Summary    SummaryResponse `json:"summary"`
	Reviews    []T             `json:"reviews"`
	NextCursor *int64          `json:"next_cursor"`
}

func newListResponse[S, T any](p Page[S], item func(S) T) ListResponse[T] {
	reviews := make([]T, 0, len(p.Reviews))
	for _, r := range p.Reviews {
		reviews = append(reviews, item(r))
	}

	return ListResponse[T]{
		Summary: SummaryResponse{
			AverageRating: p.Summary.AverageRating,
			ReviewCount:   p.Summary.Count,
		},
		Reviews:    reviews,
		NextCursor: p.NextCursor,
	}
}

func newListedReviewResponse(r ListedReview) ListedReviewResponse {
	return ListedReviewResponse{
		ID:           r.ID,
		BookingID:    r.BookingID,
		RevieweeID:   r.RevieweeID,
		RevieweeRole: r.RevieweeRole,
		Rating:       r.Rating,
		Comment:      r.Comment,
		Reviewer:     newReviewerResponse(r.ReviewerID, r.Reviewer),
		CreatedAt:    r.CreatedAt,
	}
}

func newListedDogReviewResponse(r ListedDogReview) ListedDogReviewResponse {
	return ListedDogReviewResponse{
		ID:        r.ID,
		BookingID: r.BookingID,
		DogID:     r.DogID,
		Rating:    r.Rating,
		Comment:   r.Comment,
		Reviewer:  newReviewerResponse(r.ReviewerID, r.Reviewer),
		CreatedAt: r.CreatedAt,
	}
}
