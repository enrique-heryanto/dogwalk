package chat

import "time"

// Booking status values a chat cares about, mirroring booking's.
const (
	statusPending    = "pending"
	statusConfirmed  = "confirmed"
	statusInProgress = "in_progress"
	statusCompleted  = "completed"
	statusCancelled  = "cancelled"
)

// chatOpenAfter is how long a booking's chat stays open after the walk
// ends or the booking is cancelled.
const chatOpenAfter = time.Hour

// Booking is the slice of a bookings row chat needs: who the two parties
// are and whether the thread is still open.
type Booking struct {
	ID          int64      `db:"id"`
	OwnerID     int64      `db:"owner_id"`
	WalkerID    int64      `db:"walker_id"`
	Status      string     `db:"status"`
	PaidAt      *time.Time `db:"paid_at"`
	EndedAt     *time.Time `db:"ended_at"`
	CancelledAt *time.Time `db:"cancelled_at"`
}

// Message is a messages row. ImagePath is the photo's path relative to
// UPLOAD_DIR (stored in the image_url column); ReadAt is nil until the
// recipient, the other party of the booking, reads it.
type Message struct {
	ID        int64      `db:"id"`
	BookingID int64      `db:"booking_id"`
	SenderID  int64      `db:"sender_id"`
	Body      *string    `db:"body"`
	ImagePath *string    `db:"image_url"`
	SentAt    time.Time  `db:"sent_at"`
	ReadAt    *time.Time `db:"read_at"`
}

type NewMessage struct {
	BookingID int64
	SenderID  int64
	Body      *string
	ImagePath *string
}
