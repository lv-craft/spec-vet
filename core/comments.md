# Comentários — raros, desiguais, com orçamento total medido

Núcleo agnóstico de linguagem do spec-vet. A dor: comentário de narração de
código gerado por IA — e, depois da v0.1.1, a migração do excesso para o doc
comment, que estava fora da conta. Regra-mãe: **comentário explica contrato e
porquê que o código não alcança; nunca narra. Zero interno é o padrão.**
Comentário segue o idioma dos identificadores: inglês por padrão, português
só onde o repositório já o usa consistentemente ou na borda do usuário final.

## Camada 1 — doc de API pública: 1 linha, só o não óbvio

Símbolo público não-trivial: **1 linha** com garantia ou como falha, começando
pelo nome. Segunda linha só para sentinel (quando ocorre + o que não
aconteceu), concorrência/ownership ou zero-value não óbvio. Símbolo trivial
(getter, construtor óbvio, campo óbvio): **desexporte ou omita** — doc que
repete o nome é proibido mesmo quando "obrigatório"; ou acrescenta contrato,
ou o símbolo não devia ser público. Exportar custa doc e congela API: a
primeira limpeza é exportar menos.

```go
// Charge debits the card, or returns ErrCardDeclined with no partial debit.
func Charge(ctx context.Context, card Card, amount Money) (Receipt, error)
```

## Camada 2 — interno: só o que faria um leitor competente errar

Restrição externa com fonte, invariante invisível, surpresa deliberada.
"Razão da escolha" sozinha não basta: se ninguém questionaria a alternativa,
não comente. Um comentário bom sobrevive a refactor porque fala do mundo, não
das linhas; explicação estrutural longa é ADR/spec, com no máximo uma
referência curta no código.

```go
// The issuer rejects key reuse for 24h, so the key carries the attempt number.
key := fmt.Sprintf("%s:%d", invoice.ID, attempt)
```

## Camada 3 — proibido

Narração de linha ou de bloco; repetição de nome/tipo; cabeçalho decorativo
(função que precisa de capítulos precisa ser dividida); código comentado
(apague, histórico é do controle de versão); TODO sem dono/contexto;
comentário que desmente o código (corrija um dos dois na hora).

## Orçamento total medido (doc dentro da conta)

- **Total novo (doc + interno + pacote + campo) ≤ 2 + 2/arquivo + 8% das linhas de código
  novas do diff; interno ≤ max(1, 2%).** A allowance fixa protege diff
  pequeno de API (4 símbolos × 1 linha num arquivo curto é legítimo); a taxa
  marginal baixa impede inflar código para comprar comentário — dobrar o
  código quase não sobe o teto.
- **Medido por script, não estimado:** `scripts/comment-budget.sh` na skill
  lê o diff (`git diff -U0 <base> -- '*.go'`) e imprime
  `comments=… code=… budget=…`, exit ≠ 0 se estourar. Definições operacionais
  estão no script (só linhas adicionadas fora de teste; trailing conta;
  fechamento sozinho não é código; teste fora dos dois lados).
- **Estourar não se justifica: apaga, desexporta ou inline até caber.**
  Única exceção: restrição externa longa citada com fonte no próprio
  comentário. Sem lista de justificativa na entrega — reporte o número.
  Defesa escrita de comentário é um segundo texto protegendo o primeiro.
- Teto não é meta nem orçamento a gastar: diff bom fica em metade dele ou
  menos. Desigualdade é o sinal de código humano — trecho difícil comentado,
  resto pelado; polimento uniforme é a assinatura de IA.

## Antes / depois

Antes: doc repetindo o nome + narração em toda linha. Depois: nome diz o quê,
doc de 1 linha diz o contrato, zero narração (exemplo completo e medido em
`examples/02-comentarios.md`: 5 comentários, 15 linhas de código, teto 5).

Metade da limpeza é **renomear e desexportar**, não apagar comentário: nome
de domínio e superfície pública menor dispensam o texto que nome genérico e
exportação desnecessária exigiam.
