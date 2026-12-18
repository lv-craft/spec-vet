# Exemplo 3 — Grill capado + spec mínima de uma tarefa pequena

**A regra:** antes do código, no máximo 5 perguntas — só as cuja resposta é
cara de reverter ou muda contrato, cada uma com recomendação anexada. Fato que
o repositório responde não vira pergunta. A saída da entrevista não é a
transcrição: é uma spec de uma página que dá para revisar em dois minutos.

## O pedido

> "Preciso listar os pedidos de um cliente, paginado, no pacote `orders`."

**Triagem:** API pública nova, então não é fast lane — assinatura errada aqui
custa quebrar consumidor depois. Grill + spec, mas no tamanho da tarefa.

**Inspeção (fatos, sem perguntar):** o pacote já usa `context.Context` como
primeiro parâmetro, erros sentinela com `errors.Is`, e IDs são `string`. Nada
disso entra na entrevista; a spec só segue o padrão existente.

## O grill (3 perguntas — o teto é 5, não é meta)

```
Q1. Paginação por cursor ou offset? → recomendo: cursor, estável se um
    pedido novo entrar no meio da navegação.
Q2. Cliente sem pedidos: lista vazia ou erro? → recomendo: lista vazia;
    "sem pedidos" não é falha, e verificar se o cliente existe é de outro
    serviço.
Q3. Tamanho de página fora do limite: erro ou clamp? → recomendo: clamp
    para [1, 100] com default 20, documentado no contrato — cliente de API
    interna não deveria quebrar por pedir 200.
```

Respostas do usuário: "sim para as três". Fim da entrevista. Ordenação,
formato do cursor e nome dos campos não foram perguntados: são reversíveis ou
seguem o padrão do pacote, então viram decisão registrada na spec, não
pergunta.

## A spec mínima (uma página)

```markdown
# Spec: listar pedidos de um cliente

## Contrato
- `ListByCustomer(ctx, customerID, page) (OrderPage, error)` no pacote
  `orders`; `page.Cursor` vazio = primeira página.
- Ordenação: `CreatedAt` decrescente, desempate por `ID` decrescente.
- `page.Size`: default 20, clamp para [1, 100] (Q3).
- `OrderPage.NextCursor` vazio = não há próxima página.

## Erros
- Cliente sem pedidos → página vazia, `error == nil` (Q2).
- Cursor inválido → `ErrInvalidCursor` (sentinela, testável com errors.Is).
- Cancelamento do ctx → erro do ctx, sem resultado parcial.

## Invariantes e limites
- Cursor é opaco para o consumidor; formato interno pode mudar.
- Nenhuma página retorna mais que 100 pedidos.

## Fora de escopo
- Verificar se o cliente existe (Q2). Filtros por status/data.
  Ordenação configurável. Total de pedidos do cliente.

## Aceitação (nomes de testes)
- TestListByCustomer_PrimeiraPagina_RetornaMaisRecentesPrimeiro
- TestListByCustomer_ComCursor_ContinuaSemRepetirNemPular
- TestListByCustomer_ClienteSemPedidos_RetornaPaginaVaziaSemErro
- TestListByCustomer_CursorInvalido_RetornaErrInvalidCursor
- TestListByCustomer_SizeAcimaDoMaximo_AplicaClampDe100
- TestListByCustomer_ContextoCancelado_RetornaErroDoContexto
```

Repare no que a spec **não** contém: estrutura interna, query SQL, nome de
helper, ordem de implementação. Nada disso é contrato; tudo reverte num PR
pequeno. E a aceitação são nomes de testes — depois da entrega, quem guarda o
contrato é o teste falhando no CI, não este Markdown.

## O contrato em Go

A parte mais densa da spec é a assinatura. É ela que o usuário revisa antes de
existir implementação:

```go
package orders

import (
	"context"
	"errors"
	"time"
)

// ErrInvalidCursor é retornado quando o cursor de paginação não pode ser
// interpretado. O cursor é opaco: só reutilize valores recebidos em
// OrderPage.NextCursor.
var ErrInvalidCursor = errors.New("invalid cursor")

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// Page pede uma página da listagem. Cursor vazio pede a primeira página;
// Size fora de [1, MaxPageSize] sofre clamp, e Size zero usa DefaultPageSize.
type Page struct {
	Cursor string
	Size   int
}

type Order struct {
	ID         string
	CustomerID string
	CreatedAt  time.Time
	TotalCents int64
}

// OrderPage é uma página de pedidos, do mais recente para o mais antigo.
// NextCursor vazio indica que não há próxima página.
type OrderPage struct {
	Orders     []Order
	NextCursor string
}

// Lister lista pedidos. A implementação concreta fica atrás desta interface,
// definida no pacote consumidor.
type Lister interface {
	// ListByCustomer retorna uma página dos pedidos do cliente. Cliente sem
	// pedidos retorna página vazia e erro nil; cursor inválido retorna
	// ErrInvalidCursor.
	ListByCustomer(ctx context.Context, customerID string, page Page) (OrderPage, error)
}
```

Daqui em diante o fluxo é mecânico: implementar, rodar os seis testes da
aceitação mais o lint, no máximo 2 ciclos de correção, e entregar o diff com
as três decisões do grill registradas. Se durante a implementação surgir uma
dúvida nova cara de reverter, ela volta como pergunta — dentro do mesmo teto
de 5, do qual ainda restam 2.
