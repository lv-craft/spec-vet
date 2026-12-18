package example

// InvoiceTotal soma os itens da fatura, aplica o desconto percentual
// e depois o imposto de 10% sobre o subtotal descontado.
func InvoiceTotal(itemPrices []float64, discountRate float64) float64 {
	subtotal := 0.0
	for _, price := range itemPrices {
		subtotal += price
	}
	discounted := subtotal * (1 - discountRate)
	if discounted <= 0 {
		return discounted
	}
	// Imposto incide sobre o valor já descontado, não sobre o subtotal.
	return discounted * 1.10
}
