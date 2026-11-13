package chat

import "time"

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
	var imageURL *string
	if m.ImagePath != nil {
		u := uploadURLPrefix + *m.ImagePath
		imageURL = &u
	}
	return MessageResponse{
		ID:        m.ID,
		BookingID: m.BookingID,
		SenderID:  m.SenderID,
		Body:      m.Body,
		ImageURL:  imageURL,
		SentAt:    m.SentAt,
		ReadAt:    m.ReadAt,
	}
}
