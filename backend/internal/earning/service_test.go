package earning

import (
	"context"
	"testing"
)

type fakeRepo struct{ created []NewEarning }

func (f *fakeRepo) Create(_ context.Context, n NewEarning) error {
	f.created = append(f.created, n)
	return nil
}

func (f *fakeRepo) Totals(context.Context, int64) (Totals, error) { return Totals{}, nil }

func (f *fakeRepo) ListByWalker(context.Context, int64, int64, int) ([]ListedEarning, error) {
	return nil, nil
}

func TestRecordWalk(t *testing.T) {
	tests := []struct {
		name                 string
		late                 bool
		fee, penalty, amount int64
	}{
		{"on time", false, 5_000, 0, 45_000},
		{"late", true, 5_000, 9_000, 36_000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			penalty, err := NewService(repo).RecordWalk(context.Background(), 1, 2, 50_000, tt.late)
			if err != nil {
				t.Fatal(err)
			}
			if penalty != tt.penalty {
				t.Errorf("returned penalty = %d, want %d", penalty, tt.penalty)
			}
			got := repo.created[0]
			if got.FeeAmount != tt.fee || got.PenaltyAmount != tt.penalty || got.Amount != tt.amount {
				t.Errorf("recorded fee/penalty/amount = %d/%d/%d, want %d/%d/%d",
					got.FeeAmount, got.PenaltyAmount, got.Amount, tt.fee, tt.penalty, tt.amount)
			}
		})
	}
}

func TestRecordOwnerNoShow(t *testing.T) {
	repo := &fakeRepo{}
	if err := NewService(repo).RecordOwnerNoShow(context.Background(), 1, 2, 25_000); err != nil {
		t.Fatal(err)
	}
	got := repo.created[0]
	if got.Kind != KindOwnerNoShow || got.FeeAmount != 2_500 || got.PenaltyAmount != 0 || got.Amount != 22_500 {
		t.Errorf("recorded %+v, want owner_no_show 25.000 - 2.500 fee = 22.500", got)
	}
}
