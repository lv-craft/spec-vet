# Comentários — três camadas com orçamento verificável

Núcleo agnóstico de linguagem do spec-vet. A dor que esta política ataca é o
comentário de narração típico de código gerado por IA: texto que repete o que
a linha seguinte já diz, envelhece na primeira edição e treina o leitor a
ignorar todos os comentários — inclusive os que importam.

Regra-mãe: **comentário explica contrato e porquê; nunca narra o código.**
E comentário é código: segue o idioma dos identificadores — **inglês por
padrão**, português só onde o repositório já o usa consistentemente ou na
borda voltada ao usuário final. O idioma da conversa e o desta documentação
não autorizam comentário em português; os exemplos abaixo já seguem a regra.
Se o comentário continua verdadeiro depois de renomear as variáveis, ele
provavelmente está narrando. Se ele explica algo que o código não consegue
dizer, ele está trabalhando.

## Camada 1 — documentação pública (obrigatória)

Toda API exportada/pública tem doc comment. Ele descreve **contrato**, não
implementação:

- o que a função/tipo garante, pré-condições e pós-condições;
- como ela falha: quais erros retorna e o que o chamador deve fazer com eles;
- garantias de concorrência, ownership e ciclo de vida, quando existirem;
- começa com o nome do símbolo, na convenção da linguagem (godoc, Javadoc…).

```go
// Charge debits the customer's card and returns the receipt. It returns
// ErrCardDeclined when the issuer refuses; no partial debit is made then,
// so the call can be retried with another card.
func Charge(ctx context.Context, card Card, amount Money) (Receipt, error)
```

Doc comment que só repete o nome ("// Charge charges the card") é ruído com
carimbo de obrigação: ou ele acrescenta contrato, ou o nome da função está
errado e é ele que deve mudar.

## Camada 2 — comentário interno (só porquê)

Dentro do código, comente apenas o que o leitor não consegue inferir:

- **razão da escolha** quando a alternativa óbvia foi rejeitada;
- **restrição externa** (limite de API de terceiro, bug de dependência,
  exigência regulatória) com referência à fonte;
- **invariante** que o código mantém mas não expressa;
- **surpresa deliberada**: comportamento que parece bug e não é.

```go
// The issuer rejects key reuse for 24h, so the key carries the attempt
// number, not just the invoice ID.
key := fmt.Sprintf("%s:%d", invoice.ID, attempt)
```

Um comentário interno bom sobrevive a refactor porque fala do mundo, não das
linhas. Se a explicação é estrutural e longa, ela não é comentário: é ADR
(veja o gate em `grill.md`) ou seção da spec — e o código guarda no máximo
uma referência curta.

## Camada 3 — proibido

- **Narração de linha ou de bloco**: `// increment the counter` acima de
  `counter++`; `// validate the input` acima do bloco de validação;
  `// return the result`. Narrar o bloco é narrar — a proibição não é só
  linha a linha.
- **Repetição de nome ou tipo**: `// user name` em `userName string`.
- **Cabeçalho decorativo de seção** dentro de função (`// --- validação ---`).
  Se a função precisa de capítulos, ela precisa ser dividida — e o nome de
  cada parte comenta melhor que o cabeçalho.
- **Código comentado**: apague. Histórico é trabalho do controle de versão.
- **TODO/FIXME sem dono e sem contexto**: TODO válido diz o que falta, por
  que não foi feito agora e onde está o acompanhamento (issue, ticket). Sem
  isso, é desejo, não tarefa — apague ou transforme em issue.
- **Comentário que desmente o código**: na revisão, comentário e código em
  desacordo significam que um dos dois está errado; corrija na hora, nunca
  entregue os dois.

## Orçamento verificável (não é "proporcional", é contável)

"Comentário proporcional" sem número vira comentário demais — foi defeito
observado em uso real, não hipótese. O orçamento:

- **Godoc de símbolo exportado: 1–2 linhas** de contrato e como falha. Mais
  que isso só quando houver garantia de concorrência, ownership ou ciclo de
  vida que não caiba em duas linhas — e aí cada linha extra é contrato, não
  contexto.
- **Comentário interno novo: teto de 10% das linhas de código novas do
  diff** (godoc fora da conta). Diff de 100 linhas de código admite até 10
  linhas de comentário interno; a maioria dos diffs bons fica bem abaixo.
  Estourar o teto não é proibido em absoluto — restrição externa longa e
  documentada existe — mas exige justificativa declarada na entrega.
- **Lista de justificativa na entrega:** cada comentário adicionado entra na
  entrega com uma linha dizendo o que o leitor não saberia sem ele. O que
  não se justifica em uma linha, apaga antes de entregar. Comentário que
  ninguém consegue defender não sobrevive à própria lista.
- Não há linter pronto para teto de densidade (a regra `comments-density`
  do revive cobra densidade *mínima*, o oposto) — por isso a contagem é do
  agente sobre o próprio diff, conferível por quem revisa, e métrica do
  eval.

## Antes / depois

Antes — narração em toda linha, contrato em nenhuma:

```go
// ProcessData processes the data
func ProcessData(data []Item) []Item {
    // create the result list
    var result []Item
    // iterate over the items
    for _, item := range data {
        // if the item is active, add it to the result
        if item.Active {
            result = append(result, item)
        }
    }
    // return the result
    return result
}
```

Depois — nome diz o quê, doc diz o contrato, zero narração:

```go
// ActiveItems returns only the active items, in the original order.
// It returns nil when no item is active.
func ActiveItems(items []Item) []Item {
    var active []Item
    for _, item := range items {
        if item.Active {
            active = append(active, item)
        }
    }
    return active
}
```

Note que metade da limpeza foi **renomear**, não apagar comentário: nome de
domínio dispensa a narração que nome genérico exigia. Comentário e
nomenclatura são o mesmo problema visto de dois lados.
