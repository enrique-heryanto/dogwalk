package review

import "time"

// statusCompleted mirrors booking's status value; only a finished walk can be
// reviewed.
const statusCompleted = "completed"

// Side is which party of a booking is reviewing. It decides who the review is
// about and which of the booking's review flags it sets.
type Side int

const (
	SideOwner Side = iota
	SideWalker
)

// reviews.reviewee_role values: the side of the booking the reviewee was on.
// An account can act as both owner and walker, so this - not users.role - is
// what keeps a user's walker reviews apart from their owner reviews. They
// match the role names used elsewhere ("walker", "pet-owner").
const (
	RevieweeWalker   = "walker"
	RevieweePetOwner = "pet-owner"
)

// Booking is the slice of a bookings row a review needs: who the parties
// are, whether the walk is over, and which sides have already reviewed.
type Booking struct {
	ID               int64      `db:"id"`
	OwnerID          int64      `db:"owner_id"`
	WalkerID         int64      `db:"walker_id"`
	DogID            int64      `db:"dog_id"`
	Status           string     `db:"status"`
	OwnerReviewedAt  *time.Time `db:"owner_reviewed_at"`
	WalkerReviewedAt *time.Time `db:"walker_reviewed_at"`
}

// Review is a reviews row: one party of a booking rating the other.
// RevieweeRole is RevieweeWalker or RevieweePetOwner.
type Review struct {
	ID           int64     `db:"id"`
	BookingID    int64     `db:"booking_id"`
	ReviewerID   int64     `db:"reviewer_id"`
	RevieweeID   int64     `db:"reviewee_id"`
	RevieweeRole string    `db:"reviewee_role"`
	Rating       int       `db:"rating"`
	Comment      *string   `db:"comment"`
	CreatedAt    time.Time `db:"created_at"`
}

type NewReview struct {
	BookingID    int64
	ReviewerID   int64
	RevieweeID   int64
	RevieweeRole string
	Rating       int
	Comment      *string
}

// DogReview is a dog_reviews row: the walker rating the booking's dog.
type DogReview struct {
	ID         int64     `db:"id"`
	BookingID  int64     `db:"booking_id"`
	ReviewerID int64     `db:"reviewer_id"`
	DogID      int64     `db:"dog_id"`
	Rating     int       `db:"rating"`
	Comment    *string   `db:"comment"`
	CreatedAt  time.Time `db:"created_at"`
}

type NewDogReview struct {
	BookingID  int64
	ReviewerID int64
	DogID      int64
	Rating     int
	Comment    *string
}

// Reviewer is who wrote a listed review. AvatarPath is relative to
// UPLOAD_DIR and nil when no avatar is set.
type Reviewer struct {
	Name       string  `db:"reviewer_name"`
	AvatarPath *string `db:"reviewer_avatar_path"`
}

type ListedReview struct {
	Review
	Reviewer
}

type ListedDogReview struct {
	DogReview
	Reviewer
}

// Summary is the aggregate over everything a user or dog was rated.
// AverageRating is nil when there are no reviews yet.
type Summary struct {
	AverageRating *float64 `db:"average_rating"`
	Count         int      `db:"review_count"`
}
