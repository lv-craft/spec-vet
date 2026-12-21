// Package pricing computes order prices in integer cents.
package pricing

import "errors"

// ErrNegativeSubtotal reports a negative subtotal.
var ErrNegativeSubtotal = errors.New("negative subtotal")

const (
	firstTierLimitCents  = 10_000
	secondTierLimitCents = 50_000
	firstTierRatePercent  = 5
	secondTierRatePercent = 10
)

// ProgressiveDiscount returns the marginal discount in cents, rounded half-up once.
func ProgressiveDiscount(subtotalCents int64) (int64, error) {
	if subtotalCents < 0 {
		return 0, ErrNegativeSubtotal
	}
	first := min(subtotalCents, secondTierLimitCents) - firstTierLimitCents
	second := subtotalCents - secondTierLimitCents
	// Round once at the end; per-tier rounding accumulates error.
	hundredths := max(first, 0)*firstTierRatePercent + max(second, 0)*secondTierRatePercent
	return (hundredths + 50) / 100, nil
}
