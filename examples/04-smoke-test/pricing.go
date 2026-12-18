// Package pricing calcula preços de pedido. Valores monetários são sempre
// centavos inteiros; float não entra em conta de dinheiro.
package pricing

import "errors"

// ErrNegativeSubtotal indica subtotal negativo, que não é um pedido válido.
var ErrNegativeSubtotal = errors.New("subtotal negativo")

const (
	// Limites das faixas do desconto progressivo, em centavos.
	firstTierLimitCents  = 10_000 // até R$ 100,00: sem desconto
	secondTierLimitCents = 50_000 // de R$ 100,01 a R$ 500,00: 5% sobre a parcela

	firstTierRatePercent  = 5
	secondTierRatePercent = 10 // acima de R$ 500,00: 10% sobre a parcela
)

// ProgressiveDiscount retorna o desconto progressivo de um pedido, em
// centavos, calculado de forma marginal: cada faixa incide só sobre a
// parcela do subtotal dentro dela. O arredondamento é meio-para-cima,
// aplicado uma única vez sobre o total. Subtotal negativo retorna
// ErrNegativeSubtotal; o desconto nunca excede o subtotal.
func ProgressiveDiscount(subtotalCents int64) (discountCents int64, err error) {
	if subtotalCents < 0 {
		return 0, ErrNegativeSubtotal
	}

	firstTierCents := min(subtotalCents, secondTierLimitCents) - firstTierLimitCents
	secondTierCents := subtotalCents - secondTierLimitCents

	// Soma em centésimos de centavo e arredonda uma vez no fim: arredondar
	// por faixa acumularia erro a cada faixa nova.
	hundredths := max(firstTierCents, 0)*firstTierRatePercent +
		max(secondTierCents, 0)*secondTierRatePercent
	return (hundredths + 50) / 100, nil
}
