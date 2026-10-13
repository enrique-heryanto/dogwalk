package payment

import "context"

// SimulatedGateway stands in for a real payment provider (payment is
// simulated for this project): every charge and refund succeeds.
type SimulatedGateway struct{}

func (SimulatedGateway) Charge(ctx context.Context, amount float64, method string) error {
	return nil
}

func (SimulatedGateway) Refund(ctx context.Context, amount float64, method string) error {
	return nil
}
