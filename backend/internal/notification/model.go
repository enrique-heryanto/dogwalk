package notification

// NewSubscription is a browser's push subscription as registered by userID.
// P256dh and Auth are the browser's base64url keys the payload is encrypted to.
type NewSubscription struct {
	UserID   int64
	Endpoint string
	P256dh   string
	Auth     string
}
