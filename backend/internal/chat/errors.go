package chat

import "dogwalk/pkg/apperr"

func errUnauthenticated() *apperr.Error {
	return apperr.Unauthorized("unauthenticated", "authentication required")
}

// errBookingNotFound covers a missing id and a booking the caller isn't a
// party to, so the API never confirms that a booking id exists to someone
// who can't see it.
func errBookingNotFound() *apperr.Error {
	return apperr.NotFound("booking_not_found", "booking not found")
}

func errMessageEmpty() *apperr.Error {
	return apperr.Validation("message_empty", "a message needs text or a photo")
}

func errChatClosed() *apperr.Error {
	return apperr.Conflict("chat_closed", "this booking's chat is closed")
}

func errSendFailed(err error) *apperr.Error {
	return apperr.Internal("message_send_failed", "could not send the message", err)
}

func errListFailed(err error) *apperr.Error {
	return apperr.Internal("chat_list_failed", "could not load chats", err)
}

func errMessageListFailed(err error) *apperr.Error {
	return apperr.Internal("message_list_failed", "could not load messages", err)
}

func errMarkReadFailed(err error) *apperr.Error {
	return apperr.Internal("mark_read_failed", "could not mark messages read", err)
}

func errUnreadCountFailed(err error) *apperr.Error {
	return apperr.Internal("unread_count_failed", "could not count unread messages", err)
}
