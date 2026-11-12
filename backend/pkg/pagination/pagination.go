// Package pagination is keyset paging shared by the list endpoints: the page
// size default, trimming a page fetched one row long, and the opaque cursor
// for lists that aren't sorted by insert order.
package pagination

import (
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"

	"dogwalk/pkg/apperr"
)

// DefaultLimit applies when a list request doesn't ask for a page size.
const DefaultLimit = 20

// Limit is the page size to use: n, or DefaultLimit when unset (0).
func Limit(n int) int {
	if n == 0 {
		return DefaultLimit
	}
	return n
}

// Trim takes rows fetched with limit+1: the extra row only signals that
// another page exists, whose cursor is next(last kept row). The cursor can
// be any type: an int64 id, a TimeID, ...
func Trim[T, C any](rows []T, limit int, next func(T) C) ([]T, *C) {
	if len(rows) <= limit {
		return rows, nil
	}
	rows = rows[:limit]
	c := next(rows[limit-1])
	return rows, &c
}

// TimeID is a cursor for lists sorted by a timestamp that isn't insert order
// (bookings by walk date): the timestamp, with id breaking ties. Lists sorted
// by insert order page by id alone.
type TimeID struct {
	At time.Time
	ID int64
}

// Encode makes the opaque next_cursor: "<at>|<id>" in URL-safe base64, so it
// goes into a query string as is. Nanosecond precision, so it compares
// exactly against the stored timestamp.
func (c TimeID) Encode() string {
	raw := c.At.UTC().Format(time.RFC3339Nano) + "|" + strconv.FormatInt(c.ID, 10)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// EncodeNext is Encode for a page's next cursor, nil on the last page.
func EncodeNext(c *TimeID) *string {
	if c == nil {
		return nil
	}
	s := c.Encode()
	return &s
}

// Decode reverses Encode. An empty s is no cursor (the first page). Anything
// Encode couldn't have made is a 400 invalid_cursor.
func Decode(s string) (*TimeID, error) {
	if s == "" {
		return nil, nil
	}
	c, err := decode(s)
	if err != nil {
		return nil, apperr.Wrap(apperr.KindMalformed, "invalid_cursor", "the cursor is not valid", err)
	}
	return &c, nil
}

func decode(s string) (TimeID, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return TimeID{}, err
	}
	at, id, ok := strings.Cut(string(raw), "|")
	if !ok {
		return TimeID{}, errors.New("cursor has no separator")
	}
	t, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return TimeID{}, err
	}
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return TimeID{}, err
	}
	if n <= 0 {
		return TimeID{}, errors.New("cursor id must be positive")
	}
	return TimeID{At: t, ID: n}, nil
}
