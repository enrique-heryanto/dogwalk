package booking

import (
	"encoding/base64"
	"testing"
	"time"
)

func TestNewPage(t *testing.T) {
	at := time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC)
	row := func(id int64) ListedBooking {
		return ListedBooking{Booking: Booking{ID: id, ScheduledAt: at}}
	}

	full := newPage([]ListedBooking{row(3), row(2), row(1)}, 2)
	if len(full.Bookings) != 2 || full.NextCursor == nil || *full.NextCursor != (Cursor{ScheduledAt: at, ID: 2}) {
		t.Fatalf("limit+1 rows: got %d rows, cursor %+v; want 2 rows, cursor at id 2", len(full.Bookings), full.NextCursor)
	}

	last := newPage([]ListedBooking{row(2), row(1)}, 2)
	if len(last.Bookings) != 2 || last.NextCursor != nil {
		t.Fatalf("limit rows: got %d rows, cursor %+v; want 2 rows, no cursor", len(last.Bookings), last.NextCursor)
	}
}

func TestCursorRoundTrip(t *testing.T) {
	want := Cursor{ScheduledAt: time.Date(2026, 11, 10, 10, 0, 0, 123456000, time.UTC), ID: 42}
	got, err := decodeCursor(encodeCursor(want))
	if err != nil || !got.ScheduledAt.Equal(want.ScheduledAt) || got.ID != want.ID {
		t.Fatalf("round trip: got %+v, %v; want %+v", got, err, want)
	}
}

func TestDecodeCursorRejects(t *testing.T) {
	enc := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	for name, s := range map[string]string{
		"not base64":   "%%%",
		"no separator": enc("2026-11-10T10:00:00Z"),
		"bad time":     enc("yesterday|42"),
		"bad id":       enc("2026-11-10T10:00:00Z|x"),
		"zero id":      enc("2026-11-10T10:00:00Z|0"),
	} {
		if _, err := decodeCursor(s); err == nil {
			t.Errorf("%s: decoded %q, want an error", name, s)
		}
	}
}
