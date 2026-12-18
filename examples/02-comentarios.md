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

// Inventory é a struct que representa o inventário.
type Inventory struct {
	// mu é o mutex usado para proteger o acesso concorrente.
	mu sync.Mutex
	// available é o mapa de produtos disponíveis.
	available map[string]int
}

// ErrInsufficientStock é o erro retornado quando não há estoque suficiente.
var ErrInsufficientStock = errors.New("insufficient stock")

// Reserve reserva unidades de um produto.
func (inv *Inventory) Reserve(productID string, units int) error {
	// Trava o mutex para garantir acesso exclusivo.
	inv.mu.Lock()
	// Destrava o mutex ao final da função.
	defer inv.mu.Unlock()

	// Verifica se há unidades suficientes disponíveis.
	if inv.available[productID] < units {
		// Se não houver, retorna o erro de estoque insuficiente.
		return ErrInsufficientStock
	}

	// Decrementa as unidades disponíveis.
	inv.available[productID] -= units

	// Retorna nil indicando sucesso.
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

// ErrInsufficientStock é retornado por Reserve quando o estoque disponível do
// produto é menor que o solicitado. Nesse caso nada é reservado: a reserva é
// tudo-ou-nada, nunca parcial.
var ErrInsufficientStock = errors.New("insufficient stock")

// Inventory controla o estoque disponível por produto. É seguro para uso
// concorrente; o valor zero não é utilizável, use NewInventory.
type Inventory struct {
	mu        sync.Mutex
	available map[string]int
}

// NewInventory cria um Inventory com o estoque inicial dado, por productID.
func NewInventory(available map[string]int) *Inventory {
	return &Inventory{available: available}
}

// Reserve baixa units do estoque de productID. Retorna
// ErrInsufficientStock, sem baixar nada, se o disponível for menor que units.
func (inv *Inventory) Reserve(productID string, units int) error {
	inv.mu.Lock()
	defer inv.mu.Unlock()

	// Checar e baixar sob o mesmo lock: separar os dois abriria janela para
	// duas reservas simultâneas aprovarem o mesmo estoque.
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
