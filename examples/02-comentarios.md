# Exemplo 2 — Comentários de narração → contrato e porquê

**A regra:** comentário explica contrato e porquê, nunca narra o código.
Comentário que repete a linha seguinte apodrece na primeira manutenção —
alguém muda o código, esquece o comentário, e o próximo leitor não sabe em
qual dos dois acreditar. Doc comment de API exportada é o oposto: ele diz o
que a função garante e como ela falha, que é exatamente o que a assinatura
sozinha não diz.

A tarefa: reservar unidades de um produto no estoque, com concorrência.

## Antes

Dez comentários, zero informação que o código já não dê. O único fato que
importa — o que acontece quando não há estoque — está enterrado no meio da
narração.

```go
package stock

import (
	"errors"
	"sync"
)

// Inventory is the struct that represents the inventory.
type Inventory struct {
	// mu is the mutex used to protect concurrent access.
	mu sync.Mutex
	// available is the map of available products.
	available map[string]int
}

// ErrInsufficientStock is the error returned when stock is insufficient.
var ErrInsufficientStock = errors.New("insufficient stock")

// Reserve reserves units of a product.
func (inv *Inventory) Reserve(productID string, units int) error {
	// Lock the mutex to guarantee exclusive access.
	inv.mu.Lock()
	// Unlock the mutex at the end of the function.
	defer inv.mu.Unlock()

	// Check whether enough units are available.
	if inv.available[productID] < units {
		// If not, return the insufficient stock error.
		return ErrInsufficientStock
	}

	// Decrement the available units.
	inv.available[productID] -= units

	// Return nil indicating success.
	return nil
}
```

## Depois

Dois comentários de contrato e um de porquê. O resto o código diz sozinho —
inclusive porque os nomes (`available`, `ErrInsufficientStock`) já carregam o
significado que a narração tentava repetir.

```go
package stock

import (
	"errors"
	"sync"
)

// ErrInsufficientStock is returned by Reserve when the product's available
// stock is below the requested amount. Nothing is reserved then: the
// reservation is all-or-nothing, never partial.
var ErrInsufficientStock = errors.New("insufficient stock")

// Inventory tracks available stock per product. It is safe for concurrent
// use; the zero value is not usable, use NewInventory.
type Inventory struct {
	mu        sync.Mutex
	available map[string]int
}

// NewInventory creates an Inventory with the given initial stock, by productID.
func NewInventory(available map[string]int) *Inventory {
	return &Inventory{available: available}
}

// Reserve deducts units from productID's stock. It returns
// ErrInsufficientStock, deducting nothing, if available stock is below units.
func (inv *Inventory) Reserve(productID string, units int) error {
	inv.mu.Lock()
	defer inv.mu.Unlock()

	// Check and deduct under the same lock: splitting them would open a window
	// for two concurrent reservations to approve the same stock.
	if inv.available[productID] < units {
		return ErrInsufficientStock
	}
	inv.available[productID] -= units
	return nil
}
```

O que cada comentário que sobrou está fazendo:

- `ErrInsufficientStock`: contrato de falha — quando ocorre e a garantia de
  que nada foi reservado. É o que quem chama precisa para decidir o retry.
- `Inventory`: contrato de uso — concorrência segura e valor zero inválido.
  Nenhuma das duas coisas é visível na struct.
- O comentário interno: o porquê de checar e baixar sob o mesmo lock. Sem ele,
  um refactor bem-intencionado "otimiza" a checagem para fora do lock e
  reintroduz a corrida. Comentário interno bom é o que impede um erro futuro,
  não o que descreve o presente.
Regra prática: antes de escrever um comentário, pergunte se ele diz algo que
um leitor competente, olhando só o código, não saberia. Se não diz, apague —
ou melhore o nome até o comentário ficar desnecessário.
