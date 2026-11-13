package realtime

import "encoding/json"

// Event is one push to one user: the envelope on the Redis channel and the
// value each connection receives. Data is marshalled once, at publish.
type Event struct {
	UserID int64           `json:"user_id"`
	Type   string          `json:"type"`
	Data   json.RawMessage `json:"data"`
}
