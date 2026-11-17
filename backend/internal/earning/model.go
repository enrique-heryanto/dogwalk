package earning

import "time"

// Kind values for walker_earnings.kind: what the walker was paid for.
const (
	KindWalk             = "walk"
	KindLateCancellation = "late_cancellation"
	// KindOwnerNoShow is no longer recorded (owner no-shows are a full
	// refund now); past rows keep it.
	KindOwnerNoShow = "owner_no_show"
)

// NewEarning is a walker_earnings row to insert. Amounts are whole rupiah;
// Amount = GrossAmount - FeeAmount - PenaltyAmount.
type NewEarning struct {
	WalkerID      int64
	BookingID     int64
	Kind          string
	GrossAmount   int64
	FeeAmount     int64
	PenaltyAmount int64
	Amount        int64
}

// ListedEarning is an earning with the walk it came from, so a list needs no
// request per booking.
type ListedEarning struct {
	ID            int64     `db:"id"`
	BookingID     int64     `db:"booking_id"`
	Kind          string    `db:"kind"`
	GrossAmount   int64     `db:"gross_amount"`
	FeeAmount     int64     `db:"fee_amount"`
	PenaltyAmount int64     `db:"penalty_amount"`
	Amount        int64     `db:"amount"`
	CreatedAt     time.Time `db:"created_at"`

	BookingCode string    `db:"booking_code"`
	ScheduledAt time.Time `db:"scheduled_at"`
	DogName     string    `db:"dog_name"`
	OwnerName   string    `db:"owner_name"`
}

// Totals is over a walker's whole ledger, not one page: what they earned in
// all, in whole rupiah, and from how many earnings.
type Totals struct {
	Total int64 `db:"total"`
	Count int   `db:"count"`
}

// Page is one page of a walker's earnings, newest first, plus the totals
// over all of them. NextCursor is nil on the last page.
type Page struct {
	Totals
	Earnings   []ListedEarning
	NextCursor *int64
}
