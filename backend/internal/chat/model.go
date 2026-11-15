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

// maxWalk mirrors the cap on a dog's avg_walk_time_minutes (dog/dto.go),
// which every booking's duration (D) is copied from.
const maxWalk = 3 * time.Hour

// listWindow is how far before now a booking's scheduled_at can be while its
// chat is still open, so GET /chats only reads bookings scheduled after
// now - listWindow (see CHAT_LIST_WINDOW.md in the repo root). The latest
// close is scheduled_at + 3D + 1h: a walk can start as late as the slot end
// (+D), the worker auto-ends it 2D after starting (booking's autoEndFactor),
// then the chat stays open chatOpenAfter. workerLag covers the minute jobs
// running a little behind.
const (
	workerLag  = 5 * time.Minute
	listWindow = 3*maxWalk + chatOpenAfter + workerLag
)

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

// PersonSummary is the other party of a listed chat.
type PersonSummary struct {
	ID         int64   `db:"id"`
	Name       string  `db:"name"`
	AvatarPath *string `db:"avatar_path"`
}

// DogSummary is the dog a listed chat's booking is for. A deleted dog is
// still listed: its bookings are walk history.
type DogSummary struct {
	ID         int64   `db:"id"`
	Name       string  `db:"name"`
	AvatarPath *string `db:"avatar_path"`
}

// ListedChat is one open chat in GET /chats: its booking, the caller's
// counterpart, the dog, the latest message and how many the caller hasn't
// read. The latest message is flat nullable columns, since a booking may
// have none yet and sqlx can't scan a LEFT JOIN miss into a nested struct.
// ActivityAt (latest message, else when the booking was paid) orders the list.
type ListedChat struct {
	BookingID   int64         `db:"booking_id"`
	Code        string        `db:"code"`
	Status      string        `db:"status"`
	ScheduledAt time.Time     `db:"scheduled_at"`
	Counterpart PersonSummary `db:"counterpart"`
	Dog         DogSummary    `db:"dog"`

	LastID        *int64     `db:"last_id"`
	LastSenderID  *int64     `db:"last_sender_id"`
	LastBody      *string    `db:"last_body"`
	LastImagePath *string    `db:"last_image_url"`
	LastSentAt    *time.Time `db:"last_sent_at"`
	LastReadAt    *time.Time `db:"last_read_at"`

	UnreadCount int       `db:"unread_count"`
	ActivityAt  time.Time `db:"activity_at"`
}

// LastMessage is the chat's latest message, nil when there's none yet.
func (c ListedChat) LastMessage() *Message {
	if c.LastID == nil {
		return nil
	}
	return &Message{
		ID:        *c.LastID,
		BookingID: c.BookingID,
		SenderID:  *c.LastSenderID,
		Body:      c.LastBody,
		ImagePath: c.LastImagePath,
		SentAt:    *c.LastSentAt,
		ReadAt:    c.LastReadAt,
	}
}
