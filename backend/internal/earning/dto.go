package earning

import "time"

// EarningsResponse is GET /earnings. Amounts are whole rupiah;
// platform_fee_percent is the rate new earnings are charged (each entry
// carries the fee it was actually charged).
type EarningsResponse struct {
	TotalAmount        int64             `json:"total_amount"`
	PlatformFeePercent int               `json:"platform_fee_percent"`
	Earnings           []EarningResponse `json:"earnings"`
}

type EarningResponse struct {
	ID          int64     `json:"id"`
	BookingID   int64     `json:"booking_id"`
	BookingCode string    `json:"booking_code"`
	ScheduledAt time.Time `json:"scheduled_at"`
	DogName     string    `json:"dog_name"`
	OwnerName   string    `json:"owner_name"`
	Kind        string    `json:"kind"` // "walk" | "late_cancellation"
	GrossAmount int64     `json:"gross_amount"`
	FeeAmount   int64     `json:"fee_amount"`
	Amount      int64     `json:"amount"`
	CreatedAt   time.Time `json:"created_at"`
}

// newEarningsResponse always returns a non-nil list, so an empty ledger is
// "earnings": [], not null.
func newEarningsResponse(s Summary) EarningsResponse {
	res := EarningsResponse{
		TotalAmount:        s.Total,
		PlatformFeePercent: platformFeePercent,
		Earnings:           make([]EarningResponse, 0, len(s.Earnings)),
	}
	for _, e := range s.Earnings {
		res.Earnings = append(res.Earnings, EarningResponse{
			ID:          e.ID,
			BookingID:   e.BookingID,
			BookingCode: e.BookingCode,
			ScheduledAt: e.ScheduledAt,
			DogName:     e.DogName,
			OwnerName:   e.OwnerName,
			Kind:        e.Kind,
			GrossAmount: e.GrossAmount,
			FeeAmount:   e.FeeAmount,
			Amount:      e.Amount,
			CreatedAt:   e.CreatedAt,
		})
	}
	return res
}
