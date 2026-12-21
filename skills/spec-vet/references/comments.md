# Referência Go — comentários e godoc (orçamento total)

Leia quando o orçamento estourou ou há godoc de API pública em revisão.
A regra completa está no corpo da skill (§4–§5); aqui fica o detalhe.

## GO-DOC-01 — Godoc: 1 linha, só o que a assinatura não diz

**Regra:** símbolo exportado não-trivial tem godoc de **1 linha**, começando
pelo nome, dizendo garantia ou como falha — o que o chamador não infere da
assinatura. Segunda linha só para sentinel (quando ocorre + o que não
aconteceu), concorrência/ownership ou zero-value não óbvio. Não descreva
implementação nem repita parâmetros.
**Porquê:** godoc de 2 linhas por símbolo, em código em camadas onde quase
tudo é exportado, vira um terço do arquivo — foi assim que o teto antigo
(interno <10%, godoc fora da conta) aprovava diff com ~25–38% de comentário.

```go
// Reserve deducts units, or returns ErrInsufficientStock deducting nothing.
func (inv *Inventory) Reserve(productID string, units int) error
```

**Fonte:** [Effective Go](https://go.dev/doc/effective_go), § Commentary.

## GO-DOC-02 — Símbolo trivial não ganha godoc: desexporte ou omita

**Regra:** `Name()`, construtor óbvio (`NewX` que só monta a struct), campo
óbvio e getter não têm godoc que acrescente contrato. Primeira saída:
**desexportar** (só um pacote usa → não é API). Segunda: omitir, se o lint do
repo permite. Se arquitetura/lint força exportar e documentar, 1 linha curta
— e ela entra no orçamento, para o custo de exportar ficar visível.
**Porquê:** "todo exportado documentado" + "doc que repete o nome é ruído"
eram regras contraditórias e o linter decidia pela mais verbosa. A saída não
é documentar o óbvio: é exportar menos.

## GO-DOC-03 — Interno: zero é o padrão

**Regra:** comentário interno só para restrição externa com fonte, invariante
invisível ou surpresa deliberada. Narração de linha **e de bloco**, repetição
de nome/tipo, cabeçalho decorativo, código comentado: proibidos. TODO só com
dono/contexto. Comentário em inglês, salvo convenção consistente do repo.
Teste antes de escrever: "um leitor competente, olhando só o código,
erraria sem isto?" Se não erraria, apague — ou renomeie até dispensar.
**Porquê:** narração envelhece e treina o leitor a ignorar comentário,
inclusive o que avisa de verdade. Desigualdade é o sinal de código humano:
trecho difícil comentado, resto pelado.

## GO-DOC-04 — Orçamento TOTAL medido por script (godoc dentro)

**Regra:** no diff, comentários novos totais (godoc + interno + pacote +
campo) **≤ 2 + 2/arquivo + 8% das linhas de código novas**; internos **≤ max(1, 2%)**.
Meça, não estime:

```sh
git diff -U0 <base> -- '*.go' | sh scripts/comment-budget.sh
# comments=3 internal~1 code=120 budget=13 internal_budget=2
```

Definições (as do script, para a regra não ser opinião): só linhas
adicionadas em `.go` fora de `_test.go`; linha só-comentário e trailing `//`
contam 1 cada; código é linha adicionada não-branca e não-só-comentário,
exceto fechamento sozinho (`}`/`)`/`]`). Teste fica fora dos dois lados —
tabela gorda não compra comentário em produção. Estourar **não** se resolve
com justificativa: apaga, desexporta ou inline até caber. Única exceção:
restrição externa longa citada com fonte no próprio comentário. Teto não é
meta: diff bom costuma ficar em metade dele.
**Porquê:** a v0.1.1 media só interno (<10%) sem instrumento e sem reportar o
número; o excesso migrou para o godoc, fora da conta, e o denominador
proporcional premiava código verboso. Allowance fixa protege diff pequeno de
API; taxa marginal de 8% faz inflar código quase não comprar comentário.

## GO-DOC-05 — Pacote e Deprecated, sem cerimônia

**Regra:** `// Package x …` uma vez, só em pacote público ou não óbvio;
pacote interno pequeno dispensa. `Deprecated:` no formato da ferramenta, com
substituto, quando houver deprecação de verdade.
**Porquê:** comentário de pacote duplicado diverge; `Deprecated:` em texto
livre é invisível para `go vet`/editores.

**Fonte:** [Go doc comments](https://go.dev/doc/comment), § Deprecated.
