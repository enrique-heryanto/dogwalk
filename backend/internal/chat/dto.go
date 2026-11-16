package chat

import (
	"time"

	"dogwalk/pkg/pagination"
)

// uploadURLPrefix must match the static mount in internal/app.
const uploadURLPrefix = "/uploads/"

// SendMessageRequest is the non-file part of POST /bookings/:id/messages
// (multipart). Body may be left out when a photo is sent; the service
// checks that at least one of the two is there.
type SendMessageRequest struct {
	Body *string `form:"body" json:"body" binding:"omitempty,max=2000"`
}

// MessageResponse is a message as the API returns it, and the data of the
// chat.message event.
type MessageResponse struct {
	ID        int64      `json:"id"`
	BookingID int64      `json:"booking_id"`
	SenderID  int64      `json:"sender_id"`
	Body      *string    `json:"body"`
	ImageURL  *string    `json:"image_url"`
	SentAt    time.Time  `json:"sent_at"`
	ReadAt    *time.Time `json:"read_at"`
}

func newMessageResponse(m Message) MessageResponse {
	return MessageResponse{
		ID:        m.ID,
		BookingID: m.BookingID,
		SenderID:  m.SenderID,
		Body:      m.Body,
		ImageURL:  uploadURL(m.ImagePath),
		SentAt:    m.SentAt,
		ReadAt:    m.ReadAt,
	}
}

// MarkReadRequest is POST /bookings/:id/messages/read: the newest message id
// the caller has seen. Everything the other party sent up to it is read.
type MarkReadRequest struct {
	UpTo int64 `json:"up_to" binding:"required,gt=0"`
}

// ReadEvent is the data of the chat.read event, pushed to both parties:
// ReaderID has read the other party's messages in BookingID with id <= UpTo.
type ReadEvent struct {
	BookingID int64     `json:"booking_id"`
	ReaderID  int64     `json:"reader_id"`
	UpTo      int64     `json:"up_to"`
	ReadAt    time.Time `json:"read_at"`
}

// ListMessagesQuery is the query string of GET /bookings/:id/messages.
// Before is the next_cursor of the previous page (a message id).
type ListMessagesQuery struct {
	Limit  int   `form:"limit" json:"limit" binding:"omitempty,min=1,max=50"`
	Before int64 `form:"before" json:"before" binding:"omitempty,gt=0"`
}

// MessagePageResponse is one page of a thread, newest first. Messages is
// always non-nil; next_cursor is null on the last page.
type MessagePageResponse struct {
	Messages   []MessageResponse `json:"messages"`
	NextCursor *int64            `json:"next_cursor"`
}

func newMessagePageResponse(p MessagePage) MessagePageResponse {
	messages := make([]MessageResponse, 0, len(p.Messages))
	for _, m := range p.Messages {
		messages = append(messages, newMessageResponse(m))
	}
	return MessagePageResponse{Messages: messages, NextCursor: p.NextCursor}
}

// ListChatsQuery is the query string of GET /chats. Before is the
// next_cursor of the previous page, opaque to the client. The json tags only
// name the fields in validation errors.
type ListChatsQuery struct {
	Limit  int    `form:"limit" json:"limit" binding:"omitempty,min=1,max=50"`
	Before string `form:"before" json:"before"`
}

type ChatBookingResponse struct {
	ID          int64     `json:"id"`
	Code        string    `json:"code"`
	Status      string    `json:"status"`
	ScheduledAt time.Time `json:"scheduled_at"`
}

type SummaryResponse struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
}

type ChatResponse struct {
	Booking     ChatBookingResponse `json:"booking"`
	Counterpart SummaryResponse     `json:"counterpart"`
	Dog         SummaryResponse     `json:"dog"`
	LastMessage *MessageResponse    `json:"last_message"`
	UnreadCount int                 `json:"unread_count"`
	ActivityAt  time.Time           `json:"activity_at"`
}

// ChatPageResponse is one page of GET /chats. Chats is always non-nil;
// next_cursor is null on the last page.
// UnreadResponse is GET /chats/unread: unread messages across open chats.
type UnreadResponse struct {
	Count int `json:"count"`
}

type ChatPageResponse struct {
	Chats      []ChatResponse `json:"chats"`
	NextCursor *string        `json:"next_cursor"`
}

func newChatPageResponse(p Page) ChatPageResponse {
	chats := make([]ChatResponse, 0, len(p.Chats))
	for _, c := range p.Chats {
		var last *MessageResponse
		if m := c.LastMessage(); m != nil {
			r := newMessageResponse(*m)
			last = &r
		}
		chats = append(chats, ChatResponse{
			Booking:     ChatBookingResponse{ID: c.BookingID, Code: c.Code, Status: c.Status, ScheduledAt: c.ScheduledAt},
			Counterpart: SummaryResponse{ID: c.Counterpart.ID, Name: c.Counterpart.Name, AvatarURL: uploadURL(c.Counterpart.AvatarPath)},
			Dog:         SummaryResponse{ID: c.Dog.ID, Name: c.Dog.Name, AvatarURL: uploadURL(c.Dog.AvatarPath)},
			LastMessage: last,
			UnreadCount: c.UnreadCount,
			ActivityAt:  c.ActivityAt,
		})
	}
	return ChatPageResponse{Chats: chats, NextCursor: pagination.EncodeNext(p.NextCursor)}
}

// uploadURL turns a path relative to UPLOAD_DIR into its public URL.
func uploadURL(relPath *string) *string {
	if relPath == nil {
		return nil
	}
	u := uploadURLPrefix + *relPath
	return &u
}
