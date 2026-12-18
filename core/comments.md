# Comentários proporcionais — três camadas

Núcleo agnóstico de linguagem do spec-vet. A dor que esta política ataca é o
comentário de narração típico de código gerado por IA: texto que repete o que
a linha seguinte já diz, envelhece na primeira edição e treina o leitor a
ignorar todos os comentários — inclusive os que importam.

Regra-mãe: **comentário explica contrato e porquê; nunca narra o código.**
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
// Charge debita o cartão do cliente e retorna o recibo.
// Retorna ErrCardDeclined se a operadora recusar; nesse caso nenhum
// débito parcial é feito e a chamada pode ser repetida com outro cartão.
func Charge(ctx context.Context, card Card, amount Money) (Receipt, error)
```

Doc comment que só repete o nome ("// Charge cobra o cartão") é ruído com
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
// A operadora rejeita reenvio com a mesma chave por 24h; por isso a
// chave inclui o número da tentativa, e não só o ID da fatura.
key := fmt.Sprintf("%s:%d", invoice.ID, attempt)
```

Um comentário interno bom sobrevive a refactor porque fala do mundo, não das
linhas. Se a explicação é estrutural e longa, ela não é comentário: é ADR
(veja o gate em `grill.md`) ou seção da spec — e o código guarda no máximo
uma referência curta.

## Camada 3 — proibido

- **Narração**: `// incrementa o contador` acima de `contador++`;
  `// valida o input` acima da validação; `// retorna o resultado`.
- **Repetição de nome ou tipo**: `// nome do usuário` em `userName string`.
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

## Densidade

Não há número mágico, mas há cheiro: função interna com comentário em mais de
~1/4 das linhas quase certamente está narrando, e arquivo cuja documentação
pública é menor que a narração interna inverteu as camadas. Não há linter
pronto para teto de densidade (a regra `comments-density` do revive cobra
densidade *mínima*, o oposto) — por isso densidade é julgamento de quem
revisa o diff e métrica do eval, não achado mecânico. Cada comentário novo
precisa responder "o que o leitor não saberia sem você?".

## Antes / depois

Antes — narração em toda linha, contrato em nenhuma:

```go
// ProcessData processa os dados
func ProcessData(data []Item) []Item {
    // cria a lista de resultados
    var result []Item
    // percorre os itens
    for _, item := range data {
        // se o item estiver ativo, adiciona ao resultado
        if item.Active {
            result = append(result, item)
        }
    }
    // retorna o resultado
    return result
}
```

Depois — nome diz o quê, doc diz o contrato, zero narração:

```go
// ActiveItems retorna apenas os itens ativos, na ordem original.
// Retorna nil se nenhum item estiver ativo.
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
