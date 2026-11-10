package earning

import "time"

// EarningsResponse is GET /earnings. Amounts are whole rupiah;
// platform_fee_percent and late_penalty_percent are the rates new earnings
// are charged (each entry carries the fee and penalty it was actually
// charged).
type EarningsResponse struct {
	TotalAmount        int64             `json:"total_amount"`
	PlatformFeePercent int               `json:"platform_fee_percent"`
	LatePenaltyPercent int               `json:"late_penalty_percent"`
	Earnings           []EarningResponse `json:"earnings"`
}

type EarningResponse struct {
	ID            int64     `json:"id"`
	BookingID     int64     `json:"booking_id"`
	BookingCode   string    `json:"booking_code"`
	ScheduledAt   time.Time `json:"scheduled_at"`
	DogName       string    `json:"dog_name"`
	OwnerName     string    `json:"owner_name"`
	Kind          string    `json:"kind"` // "walk" | "late_cancellation" | "owner_no_show"
	GrossAmount   int64     `json:"gross_amount"`
	FeeAmount     int64     `json:"fee_amount"`
	PenaltyAmount int64     `json:"penalty_amount"` // a late walk's penalty (ST08), refunded to the owner; 0 otherwise
	Amount        int64     `json:"amount"`         // gross_amount - fee_amount - penalty_amount
	CreatedAt     time.Time `json:"created_at"`
}

// newEarningsResponse always returns a non-nil list, so an empty ledger is
// "earnings": [], not null.
func newEarningsResponse(s Summary) EarningsResponse {
	res := EarningsResponse{
		TotalAmount:        s.Total,
		PlatformFeePercent: platformFeePercent,
		LatePenaltyPercent: latePenaltyPercent,
		Earnings:           make([]EarningResponse, 0, len(s.Earnings)),
	}
	for _, e := range s.Earnings {
		res.Earnings = append(res.Earnings, EarningResponse{
			ID:            e.ID,
			BookingID:     e.BookingID,
			BookingCode:   e.BookingCode,
			ScheduledAt:   e.ScheduledAt,
			DogName:       e.DogName,
			OwnerName:     e.OwnerName,
			Kind:          e.Kind,
			GrossAmount:   e.GrossAmount,
			FeeAmount:     e.FeeAmount,
			PenaltyAmount: e.PenaltyAmount,
			Amount:        e.Amount,
			CreatedAt:     e.CreatedAt,
		})
	}
	return res
}
