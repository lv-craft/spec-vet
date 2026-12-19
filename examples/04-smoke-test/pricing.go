// Package pricing computes order prices. Money is always integer cents;
// floats never enter money math.
package pricing

import "errors"

// ErrNegativeSubtotal reports a negative subtotal, which is not a valid order.
var ErrNegativeSubtotal = errors.New("negative subtotal")

const (
	firstTierLimitCents  = 10_000 // up to R$ 100.00: no discount
	secondTierLimitCents = 50_000 // R$ 100.01 to R$ 500.00: 5% on the slice

	firstTierRatePercent  = 5
	secondTierRatePercent = 10 // above R$ 500.00: 10% on the slice
)

// ProgressiveDiscount returns the marginal progressive discount in cents,
// rounded half-up once; a negative subtotal returns ErrNegativeSubtotal.
func ProgressiveDiscount(subtotalCents int64) (discountCents int64, err error) {
	if subtotalCents < 0 {
		return 0, ErrNegativeSubtotal
	}

	firstTierCents := min(subtotalCents, secondTierLimitCents) - firstTierLimitCents
	secondTierCents := subtotalCents - secondTierLimitCents

	// Sum in hundredths of a cent and round once at the end: rounding per
	// tier would accumulate error with each new tier.
	hundredths := max(firstTierCents, 0)*firstTierRatePercent +
		max(secondTierCents, 0)*secondTierRatePercent
	return (hundredths + 50) / 100, nil
}
