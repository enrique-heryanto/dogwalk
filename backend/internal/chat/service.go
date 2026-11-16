package chat

import (
	"context"
	"errors"
	"io"
	"log"
	"math"
	"strings"
	"time"

	"dogwalk/pkg/clock"
	"dogwalk/pkg/imageupload"
	"dogwalk/pkg/pagination"
)

const (
	// photoDir is the sub-directory of UPLOAD_DIR chat photos go to.
	photoDir = "chat-photos"
	// photoFormField is the multipart field a photo arrives in; upload error
	// codes are prefixed with it (photo_too_large, ...).
	photoFormField = "photo"
	// eventMessage is the realtime event a sent message is pushed as.
	eventMessage = "chat.message"
	// eventRead tells a sender the other party has read their messages.
	eventRead = "chat.read"
	// maxPreviewRunes caps a message's text in its push notification; lock
	// screens cut it shorter anyway.
	maxPreviewRunes = 100
)

type Repository interface {
	GetBooking(ctx context.Context, bookingID, userID int64) (Booking, error)
	Create(ctx context.Context, n NewMessage) (Message, error)
	ListMessages(ctx context.Context, bookingID, before int64, limit int) ([]Message, error)
	MarkRead(ctx context.Context, bookingID, readerID, upTo int64, at time.Time) (int64, error)
	ListChats(ctx context.Context, userID int64, cutoff, since time.Time, before *pagination.TimeID, limit int) ([]ListedChat, error)
	CountUnread(ctx context.Context, userID int64, cutoff, since time.Time) (int, error)
}

// PhotoStore keeps chat photos (internal/platform/storage).
type PhotoStore interface {
	Save(ctx context.Context, relPath string, r io.Reader) error
	Delete(ctx context.Context, relPath string) error
}

// Notifier sends a push notification to a user's browsers, even with the
// app closed (internal/notification). Best-effort, so it returns nothing.
type Notifier interface {
	Notify(ctx context.Context, userID int64, kind, message string, bookingID int64)
}

// Publisher pushes an event to one user's open streams (internal/realtime).
type Publisher interface {
	Publish(ctx context.Context, userID int64, typ string, data any) error
}

// SendParams is one message from SenderID in BookingID's thread: text,
// a photo, or both. Photo is nil when none was sent.
type SendParams struct {
	BookingID int64
	SenderID  int64
	Body      *string
	Photo     io.Reader
}

// ListParams is one page of UserID's open chats. Before is the previous
// page's next cursor (nil: from the latest); Limit 0 means
// pagination.DefaultLimit.
type ListParams struct {
	UserID int64
	Before *pagination.TimeID
	Limit  int
}

// Page is one page of chats. NextCursor is nil on the last page.
type Page struct {
	Chats      []ListedChat
	NextCursor *pagination.TimeID
}

// ListMessagesParams is one page of BookingID's thread as UserID sees it.
// Before is the previous page's NextCursor; 0 starts from the newest. Limit
// 0 means pagination.DefaultLimit.
type ListMessagesParams struct {
	BookingID int64
	UserID    int64
	Before    int64
	Limit     int
}

// MarkReadParams marks BookingID's messages up to message id UpTo as read
// by UserID.
type MarkReadParams struct {
	BookingID int64
	UserID    int64
	UpTo      int64
}

// MessagePage is one page of a thread. NextCursor is nil on the last page.
type MessagePage struct {
	Messages   []Message
	NextCursor *int64
}

type Service struct {
	repo      Repository
	photos    PhotoStore
	publisher Publisher
	notifier  Notifier
	clock     clock.Clock
}

func NewService(repo Repository, photos PhotoStore, publisher Publisher, notifier Notifier, clock clock.Clock) *Service {
	return &Service{repo: repo, photos: photos, publisher: publisher, notifier: notifier, clock: clock}
}

// Send posts a message to a booking's chat (ST09, ST10) and pushes it to
// both parties. The photo is checked first and written only once the chat
// is known to be open, so a refused send never leaves a file behind.
func (s *Service) Send(ctx context.Context, p SendParams) (Message, error) {
	var body *string
	if p.Body != nil {
		if trimmed := strings.TrimSpace(*p.Body); trimmed != "" {
			body = &trimmed
		}
	}
	if body == nil && p.Photo == nil {
		return Message{}, errMessageEmpty()
	}

	var relPath string
	var photo io.Reader
	if p.Photo != nil {
		var err error
		if relPath, photo, err = imageupload.Prepare(p.Photo, photoDir); err != nil {
			return Message{}, imageupload.ResolveError(photoFormField, err)
		}
	}

	b, err := s.repo.GetBooking(ctx, p.BookingID, p.SenderID)
	if err != nil {
		if errors.Is(err, ErrBookingNotFound) {
			return Message{}, errBookingNotFound()
		}
		return Message{}, errSendFailed(err)
	}
	if !chatOpen(b, s.clock.Now()) {
		return Message{}, errChatClosed()
	}

	n := NewMessage{BookingID: b.ID, SenderID: p.SenderID, Body: body}
	if photo != nil {
		if err := s.photos.Save(ctx, relPath, photo); err != nil {
			return Message{}, imageupload.ResolveError(photoFormField, err)
		}
		n.ImagePath = &relPath
	}

	m, err := s.repo.Create(ctx, n)
	if err != nil {
		if n.ImagePath != nil {
			if delErr := s.photos.Delete(ctx, relPath); delErr != nil {
				log.Printf("chat photo cleanup failed for %q: %v", relPath, delErr)
			}
		}
		return Message{}, errSendFailed(err)
	}

	// The sender gets it too, for their other open tabs. The message is
	// saved, so a failed push is only logged: clients catch up on refetch.
	data := newMessageResponse(m)
	for _, userID := range []int64{b.OwnerID, b.WalkerID} {
		if err := s.publisher.Publish(ctx, userID, eventMessage, data); err != nil {
			log.Printf("chat: push message %d to user %d failed: %v", m.ID, userID, err)
		}
	}

	recipientID := b.OwnerID
	if p.SenderID == b.OwnerID {
		recipientID = b.WalkerID
	}
	s.notifier.Notify(ctx, recipientID, "chat_message", notificationPreview(body), b.ID)

	return m, nil
}

// List pages the caller's open chats, latest activity first. A chat that
// gets a message while the client is paging jumps above the cursor; the
// client sees it through chat.message and by reloading the first page.
func (s *Service) List(ctx context.Context, p ListParams) (Page, error) {
	limit := pagination.Limit(p.Limit)
	now := s.clock.Now()
	chats, err := s.repo.ListChats(ctx, p.UserID, now.Add(-chatOpenAfter), now.Add(-listWindow), p.Before, limit+1)
	if err != nil {
		return Page{}, errListFailed(err)
	}

	chats, next := pagination.Trim(chats, limit, func(c ListedChat) pagination.TimeID {
		return pagination.TimeID{At: c.ActivityAt, ID: c.BookingID}
	})
	return Page{Chats: chats, NextCursor: next}, nil
}

// UnreadCount is how many messages wait on userID across their open chats:
// the sum of GET /chats' unread counts, for the Chat tab badge.
func (s *Service) UnreadCount(ctx context.Context, userID int64) (int, error) {
	now := s.clock.Now()
	n, err := s.repo.CountUnread(ctx, userID, now.Add(-chatOpenAfter), now.Add(-listWindow))
	if err != nil {
		return 0, errUnreadCountFailed(err)
	}
	return n, nil
}

// ListMessages pages a booking's thread, newest first, for either party.
// A closed chat is still readable; only sending stops.
func (s *Service) ListMessages(ctx context.Context, p ListMessagesParams) (MessagePage, error) {
	if _, err := s.repo.GetBooking(ctx, p.BookingID, p.UserID); err != nil {
		if errors.Is(err, ErrBookingNotFound) {
			return MessagePage{}, errBookingNotFound()
		}
		return MessagePage{}, errMessageListFailed(err)
	}

	before := p.Before
	if before == 0 {
		before = math.MaxInt64
	}
	limit := pagination.Limit(p.Limit)
	messages, err := s.repo.ListMessages(ctx, p.BookingID, before, limit+1)
	if err != nil {
		return MessagePage{}, errMessageListFailed(err)
	}

	messages, next := pagination.Trim(messages, limit, func(m Message) int64 { return m.ID })
	return MessagePage{Messages: messages, NextCursor: next}, nil
}

// MarkRead marks the other party's messages up to p.UpTo as read by the
// caller. It works on a closed chat too, since that can still be read.
// chat.read goes to both parties, like chat.message: the sender for their
// ticks, the reader for their other tabs' unread counts.
func (s *Service) MarkRead(ctx context.Context, p MarkReadParams) error {
	b, err := s.repo.GetBooking(ctx, p.BookingID, p.UserID)
	if err != nil {
		if errors.Is(err, ErrBookingNotFound) {
			return errBookingNotFound()
		}
		return errMarkReadFailed(err)
	}

	now := s.clock.Now()
	n, err := s.repo.MarkRead(ctx, b.ID, p.UserID, p.UpTo, now)
	if err != nil {
		return errMarkReadFailed(err)
	}
	if n == 0 {
		return nil
	}

	data := ReadEvent{BookingID: b.ID, ReaderID: p.UserID, UpTo: p.UpTo, ReadAt: now}
	for _, userID := range []int64{b.OwnerID, b.WalkerID} {
		if err := s.publisher.Publish(ctx, userID, eventRead, data); err != nil {
			log.Printf("chat: push read of booking %d to user %d failed: %v", b.ID, userID, err)
		}
	}
	return nil
}

// chatOpen reports whether b's chat still takes messages at now: while the
// booking is live, and for chatOpenAfter once the walk ended or a paid
// booking was cancelled. An unpaid booking was never visible to the walker,
// so it has no chat. repository.go's openChatFilter is the same rule in SQL.
func chatOpen(b Booking, now time.Time) bool {
	switch b.Status {
	case statusPending, statusConfirmed, statusInProgress:
		return true
	case statusCompleted:
		return b.EndedAt != nil && now.Before(b.EndedAt.Add(chatOpenAfter))
	case statusCancelled:
		return b.PaidAt != nil && b.CancelledAt != nil && now.Before(b.CancelledAt.Add(chatOpenAfter))
	default:
		return false
	}
}

// notificationPreview is the push notification's body: the text, cut to
// maxPreviewRunes, or a note for a photo-only message.
func notificationPreview(body *string) string {
	if body == nil {
		return "Sent a photo"
	}
	if r := []rune(*body); len(r) > maxPreviewRunes {
		return string(r[:maxPreviewRunes]) + "…"
	}
	return *body
}
