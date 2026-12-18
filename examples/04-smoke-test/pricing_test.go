package pricing

import (
	"errors"
	"testing"
)

func TestProgressiveDiscount_QuandoSubtotalAbaixoDaPrimeiraFaixa_RetornaZero(t *testing.T) {
	for _, subtotalCents := range []int64{0, 8_000, 10_000} {
		discountCents, err := ProgressiveDiscount(subtotalCents)
		if err != nil {
			t.Fatalf("ProgressiveDiscount(%d) erro inesperado: %v", subtotalCents, err)
		}
		if discountCents != 0 {
			t.Errorf("ProgressiveDiscount(%d) = %d, want 0", subtotalCents, discountCents)
		}
	}
}

func TestProgressiveDiscount_QuandoSubtotalNaSegundaFaixa_DescontaSoAParcela(t *testing.T) {
	cases := []struct {
		name          string
		subtotalCents int64
		wantCents     int64
	}{
		{"meio da faixa", 30_000, 1_000},
		{"limite da faixa", 50_000, 2_000},
		{"acima da faixa soma as parcelas", 60_000, 3_000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			discountCents, err := ProgressiveDiscount(tc.subtotalCents)
			if err != nil {
				t.Fatalf("ProgressiveDiscount(%d) erro inesperado: %v", tc.subtotalCents, err)
			}
			if discountCents != tc.wantCents {
				t.Errorf("ProgressiveDiscount(%d) = %d, want %d", tc.subtotalCents, discountCents, tc.wantCents)
			}
		})
	}
}

func TestProgressiveDiscount_QuandoFracaoDeCentavo_ArredondaMeioParaCima(t *testing.T) {
	// 5% de 10 centavos = 0,5 centavo, que sobe para 1; 5% de 9 = 0,45, que fica 0.
	discountCents, err := ProgressiveDiscount(10_010)
	if err != nil {
		t.Fatalf("ProgressiveDiscount(10010) erro inesperado: %v", err)
	}
	if discountCents != 1 {
		t.Errorf("ProgressiveDiscount(10010) = %d, want 1", discountCents)
	}
	discountCents, err = ProgressiveDiscount(10_009)
	if err != nil {
		t.Fatalf("ProgressiveDiscount(10009) erro inesperado: %v", err)
	}
	if discountCents != 0 {
		t.Errorf("ProgressiveDiscount(10009) = %d, want 0", discountCents)
	}
}

func TestProgressiveDiscount_QuandoSubtotalNegativo_RetornaErrNegativeSubtotal(t *testing.T) {
	_, err := ProgressiveDiscount(-1)
	if !errors.Is(err, ErrNegativeSubtotal) {
		t.Errorf("ProgressiveDiscount(-1) erro = %v, want ErrNegativeSubtotal", err)
	}
}
