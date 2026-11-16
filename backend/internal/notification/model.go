package notification

// NewSubscription is a browser's push subscription as registered by userID.
// P256dh and Auth are the browser's base64url keys the payload is encrypted to.
type NewSubscription struct {
	UserID   int64
	Endpoint string
	P256dh   string
	Auth     string
}

// Subscription is a push_subscriptions row.
type Subscription struct {
	ID       int64  `db:"id"`
	UserID   int64  `db:"user_id"`
	Endpoint string `db:"endpoint"`
	P256dh   string `db:"p256dh"`
	Auth     string `db:"auth"`
}

// Message is the push payload the service worker (frontend public/sw.js)
// shows: URL is a same-origin path opened on click, Tag collapses repeated
// notifications for one booking or chat into one.
type Message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag"`
}
