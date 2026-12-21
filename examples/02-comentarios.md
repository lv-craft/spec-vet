# Exemplo 2 — Comentários: orçamento total, godoc dentro da conta

**A regra:** zero comentário interno é o padrão; godoc de 1 linha só onde a
assinatura não alcança; total novo (godoc + interno) ≤ 2 + 2/arquivo + 8% das linhas de
código novas, **medido por script no diff**. A versão anterior deste exemplo
tinha 10 linhas de comentário para ~26 de código (~38%) e passava no teto
antigo porque godoc estava fora da conta — era a régua que estava errada,
inclusive com um godoc repetindo o nome (`NewInventory creates an
Inventory…`). A correção foi cortar cada godoc para a única informação que
a assinatura não dá — no construtor, a posse do mapa (o original
compartilhava o mapa do chamador sem dizer).

## Antes

Dez comentários, zero informação nova; o fato que importa (nada é reservado
quando falta estoque) enterrado na narração. (Código omitido por brevidade
nesta revisão do exemplo; ver histórico do arquivo.)

## Depois — 5 comentários, 15 linhas de código, teto 5

Medido com `scripts/comment-budget.sh` sobre este diff:
`comments=5 internal~1 code=15 budget=5 internal_budget=1`.

```go
package stock

import (
	"errors"
	"sync"
)

// ErrInsufficientStock is returned when stock is below the request; nothing is deducted then.
var ErrInsufficientStock = errors.New("insufficient stock")

// Inventory tracks available stock per product and is safe for concurrent use.
type Inventory struct {
	mu        sync.Mutex
	available map[string]int
}

// NewInventory takes ownership of available; the caller must not mutate it afterwards.
func NewInventory(available map[string]int) *Inventory {
	return &Inventory{available: available}
}

// Reserve deducts units, or returns ErrInsufficientStock deducting nothing.
func (inv *Inventory) Reserve(productID string, units int) error {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	// Check and deduct under one lock, or two reservations approve the same stock.
	if inv.available[productID] < units {
		return ErrInsufficientStock
	}
	inv.available[productID] -= units
	return nil
}
```

O que sobrou e por quê: o sentinel diz a garantia (nada é baixado), o tipo
diz concorrência, `Reserve` diz como falha, e o único interno impede um
refactor de tirar a checagem do lock. Todo o resto o nome já diz. Se o
orçamento estourar num diff real, a saída é apagar/desexportar/inline — não
escrever justificativa.
