# Exemplo 3 — Grill que não fabrica requisito + spec de 6 linhas

**A regra:** fast lane é o padrão; grill só para decisão cara de reverter, e
recomendação é a opção mais simples. A versão anterior deste exemplo
transformava "listar pedidos paginado" em cursor opaco + clamp [1,100] +
sentinel novo + 6 testes — requisito fabricado pela entrevista. Abaixo, o
mesmo pedido sem as voltas.

## O pedido

> "Preciso listar os pedidos de um cliente, paginado, no pacote `orders`."

**Inspeção (fatos, sem perguntar):** o pacote já pagina por offset
(`Page{Offset, Limit}`), usa `ctx` primeiro e IDs `string`. Paginação,
ordenação e limite seguem o padrão existente — não viram pergunta nem
invenção. Resta **uma** decisão de contrato:

```
Q1. Cliente sem pedidos: página vazia ou erro? → recomendo: página vazia;
    "sem pedidos" não é falha.
```

Resposta: "sim". Fim do grill — 1 pergunta, porque só havia uma decisão cara.
Cursor, clamp e sentinel não foram criados: ninguém pediu, o repo não usa,
e cada um custaria contrato para manter.

## A spec (6 linhas)

```markdown
# Spec: listar pedidos de um cliente
Contrato: `ListByCustomer(ctx, customerID, page) (OrderPage, error)`,
paginação offset do pacote, `CreatedAt` desc.
Erros: cliente sem pedidos → página vazia, nil (Q1).
Fora de escopo: filtros, ordenação configurável, total de pedidos.
Aceitação: TestListByCustomer_FirstPage_ReturnsNewestFirst,
TestListByCustomer_CustomerWithoutOrders_ReturnsEmptyPage
```

## O contrato em Go (godoc em inglês, 1 linha, contado no orçamento)

```go
package orders

import "context"

// Lister lists a customer's orders, newest first; no orders is an empty page, not an error.
type Lister interface {
	ListByCustomer(ctx context.Context, customerID string, page Page) (OrderPage, error)
}
```

`Page`, `Order` e `OrderPage` reusam os tipos/padrão do pacote — campo óbvio
não ganha godoc, tipo trivial não ganha parágrafo. Daqui: implementar, rodar
os 2 testes de aceitação + lint + orçamento de comentários, entregar em 4
itens. Se um dia offset doer (instabilidade medida), cursor vira decisão
nova com custo dito — não nasce por completude.
