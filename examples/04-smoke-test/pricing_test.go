package pricing

import (
	"errors"
	"testing"
)

func TestProgressiveDiscount_WhenSubtotalBelowFirstBand_ReturnsZero(t *testing.T) {
	for _, subtotalCents := range []int64{0, 8_000, 10_000} {
		discountCents, err := ProgressiveDiscount(subtotalCents)
		if err != nil {
			t.Fatalf("ProgressiveDiscount(%d) unexpected error: %v", subtotalCents, err)
		}
		if discountCents != 0 {
			t.Errorf("ProgressiveDiscount(%d) = %d, want 0", subtotalCents, discountCents)
		}
	}
}

func TestProgressiveDiscount_WhenSubtotalInSecondBand_DiscountsOnlyTheSlice(t *testing.T) {
	cases := []struct {
		name          string
		subtotalCents int64
		wantCents     int64
	}{
		{"middle of band", 30_000, 1_000},
		{"band limit", 50_000, 2_000},
		{"above band sums slices", 60_000, 3_000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			discountCents, err := ProgressiveDiscount(tc.subtotalCents)
			if err != nil {
				t.Fatalf("ProgressiveDiscount(%d) unexpected error: %v", tc.subtotalCents, err)
			}
			if discountCents != tc.wantCents {
				t.Errorf("ProgressiveDiscount(%d) = %d, want %d", tc.subtotalCents, discountCents, tc.wantCents)
			}
		})
	}
}

func TestProgressiveDiscount_WhenFractionOfCent_RoundsHalfUp(t *testing.T) {
	// 5% of 10 cents = 0.5 cent, rounds up to 1; 5% of 9 = 0.45, stays 0.
	discountCents, err := ProgressiveDiscount(10_010)
	if err != nil {
		t.Fatalf("ProgressiveDiscount(10010) unexpected error: %v", err)
	}
	if discountCents != 1 {
		t.Errorf("ProgressiveDiscount(10010) = %d, want 1", discountCents)
	}
	discountCents, err = ProgressiveDiscount(10_009)
	if err != nil {
		t.Fatalf("ProgressiveDiscount(10009) unexpected error: %v", err)
	}
	if discountCents != 0 {
		t.Errorf("ProgressiveDiscount(10009) = %d, want 0", discountCents)
	}
}

func TestProgressiveDiscount_WhenSubtotalNegative_ReturnsErrNegativeSubtotal(t *testing.T) {
	_, err := ProgressiveDiscount(-1)
	if !errors.Is(err, ErrNegativeSubtotal) {
		t.Errorf("ProgressiveDiscount(-1) erro = %v, want ErrNegativeSubtotal", err)
	}
}
