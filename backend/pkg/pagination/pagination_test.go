package pagination

import (
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"dogwalk/pkg/apperr"
)

func TestLimit(t *testing.T) {
	if got := Limit(0); got != DefaultLimit {
		t.Errorf("Limit(0) = %d, want %d", got, DefaultLimit)
	}
	if got := Limit(5); got != 5 {
		t.Errorf("Limit(5) = %d, want 5", got)
	}
}

func TestTrimByID(t *testing.T) {
	id := func(n int64) int64 { return n }

	rows, next := Trim([]int64{3, 2, 1}, 2, id)
	if len(rows) != 2 || next == nil || *next != 2 {
		t.Fatalf("limit+1 rows: got %v, cursor %v; want 2 rows, cursor 2", rows, next)
	}

	rows, next = Trim([]int64{2, 1}, 2, id)
	if len(rows) != 2 || next != nil {
		t.Fatalf("limit rows: got %v, cursor %v; want 2 rows, no cursor", rows, next)
	}
}

func TestTrimByTimeID(t *testing.T) {
	at := time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC)
	type row struct {
		at time.Time
		id int64
	}
	key := func(r row) TimeID { return TimeID{At: r.at, ID: r.id} }

	rows, next := Trim([]row{{at, 3}, {at, 2}, {at, 1}}, 2, key)
	if len(rows) != 2 || next == nil || *next != (TimeID{At: at, ID: 2}) {
		t.Fatalf("got %d rows, cursor %+v; want 2 rows, cursor at id 2", len(rows), next)
	}
}

func TestTimeIDRoundTrip(t *testing.T) {
	want := TimeID{At: time.Date(2026, 11, 10, 10, 0, 0, 123456000, time.UTC), ID: 42}
	got, err := Decode(want.Encode())
	if err != nil || got == nil || !got.At.Equal(want.At) || got.ID != want.ID {
		t.Fatalf("round trip: got %+v, %v; want %+v", got, err, want)
	}
}

func TestEncodeNext(t *testing.T) {
	if EncodeNext(nil) != nil {
		t.Error("EncodeNext(nil) should be nil")
	}
}

func TestDecodeEmpty(t *testing.T) {
	if c, err := Decode(""); c != nil || err != nil {
		t.Fatalf("Decode(\"\") = %+v, %v; want nil, nil", c, err)
	}
}

func TestDecodeRejects(t *testing.T) {
	enc := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	for name, s := range map[string]string{
		"not base64":   "%%%",
		"no separator": enc("2026-11-10T10:00:00Z"),
		"bad time":     enc("yesterday|42"),
		"bad id":       enc("2026-11-10T10:00:00Z|x"),
		"zero id":      enc("2026-11-10T10:00:00Z|0"),
	} {
		_, err := Decode(s)
		var appErr *apperr.Error
		if !errors.As(err, &appErr) || appErr.Code != "invalid_cursor" || appErr.Kind != apperr.KindMalformed {
			t.Errorf("%s: Decode(%q) err = %v, want malformed invalid_cursor", name, s, err)
		}
	}
}
