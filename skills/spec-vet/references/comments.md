# Referência Go — comentários e godoc

Cards curtos, lidos sob demanda. A política completa de três camadas está em
o núcleo do spec-vet (`core/comments.md` na raiz do repositório);
aqui ficam só as regras específicas de Go — o resumo das três camadas
está no corpo da skill, então este arquivo se sustenta sozinho.

## GO-DOC-01 — Godoc de símbolo exportado começa com o nome e descreve contrato

**Regra:** `// Charge debita…`, começando pelo nome do símbolo, dizendo
garantia, pré-condição e como falha (quais erros). Não descreva a
implementação: ela muda sem avisar o leitor da documentação.
**Porquê:** godoc é a página pública do pacote (pkg.go.dev); comentário que
não começa com o nome quebra a convenção que ferramentas e leitores esperam,
e contrato é o que o chamador precisa para usar sem abrir o fonte.

```go
// ActiveItems retorna apenas os itens ativos, na ordem original.
// Retorna nil se nenhum item estiver ativo.
func ActiveItems(items []Item) []Item
```

**Fonte:** [Effective Go](https://go.dev/doc/effective_go), § Commentary; [Google Go Style Guide — Decisions](https://google.github.io/styleguide/go/decisions.html), § Comments.

## GO-DOC-02 — Comentário de pacote: um por pacote, no arquivo principal

**Regra:** pacote público tem `// Package invoice …` uma única vez, dizendo o
que o pacote oferece e, se houver, um exemplo mínimo de uso. Pacote interno
pequeno e óbvio dispensa — cerimônia sem leitor é custo.
**Porquê:** é a primeira coisa que quem avalia a dependência lê; duplicado em
vários arquivos, diverge em silêncio (o linter `godoclint` pega duplicação e
formato).

**Fonte:** [Effective Go](https://go.dev/doc/effective_go), § Commentary; linter `godoclint` na config do spec-vet.

## GO-DOC-03 — Interno só porquê; narração é proibida

**Regra:** dentro da função, comente razão da escolha, restrição externa,
invariante ou surpresa deliberada. `// valida o input`, `// percorre a
lista`, cabeçalho decorativo de seção e código comentado não entram. TODO só
com dono/contexto/acompanhamento.
**Porquê:** narração envelhece na primeira edição e treina o leitor a ignorar
comentário — inclusive o que avisa de verdade. Não há linter de teto de
densidade (o `comments-density` do revive cobra mínimo); quem pega narração
é a revisão do diff.

**Fonte:** política do spec-vet (núcleo, camadas 2 e 3).

## GO-DOC-04 — `Deprecated:` no formato que a ferramenta entende

**Regra:** símbolo obsoleto ganha parágrafo começando com `Deprecated:`,
dizendo o substituto e, se souber, quando some. Sem substituto indicado,
deprecação é só um aviso de que algo vai quebrar.
**Porquê:** `go vet`/editores reconhecem o formato exato e avisam quem usa;
texto livre ("não use mais") é invisível para a ferramenta.

```go
// Deprecated: use ChargeWithCard. Será removido na v2.
func Charge(card Card, amount Money) (Receipt, error)
```

**Fonte:** [Go doc comments](https://go.dev/doc/comment), § Deprecated.
