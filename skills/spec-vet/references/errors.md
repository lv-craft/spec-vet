# Referência Go — erros

Cards curtos, lidos sob demanda. Cada card: regra, porquê, exemplo mínimo,
fonte. Precedência geral da skill vale aqui: convenção do repositório vence o
card; o card vence hábito.

## GO-ERR-01 — Trate o erro uma vez: log **ou** return, nunca os dois

**Regra:** quem retorna o erro não loga; quem loga não retorna (ou retorna
sentinel já tratado na borda). Log + return duplica o mesmo fato em toda
camada da pilha.
**Porquê:** erro logado 5 vezes vira ruído e esconde o erro novo; a borda do
sistema é quem sabe o contexto final (request, job, usuário).

```go
// ruim: loga e retorna — a camada de cima loga de novo
if err != nil { log.Printf("charge: %v", err); return err }
// bom: só retorna com contexto; a borda loga uma vez
if err != nil { return fmt.Errorf("charge invoice %s: %w", id, err) }
```

**Fonte:** [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md), § Handle Errors Once.

## GO-ERR-02 — Wrap com `%w` e contexto que acrescenta informação

**Regra:** envolva com `fmt.Errorf("...: %w", err)` adicionando o dado que só
esta camada conhece (ID, operação, chave). Sem contexto novo, retorne o erro
como veio.
**Porquê:** `%w` preserva `errors.Is/As`; contexto repetido ("failed to
charge: failed to pay: failed to…") não informa nada e polui o log.

```go
return fmt.Errorf("reserve stock for order %s: %w", orderID, err)
```

**Fonte:** [Google Go Style Guide — Decisions](https://google.github.io/styleguide/go/decisions.html), § Error wrapping; [Uber](https://github.com/uber-go/guide/blob/master/style.md), § Error Wrapping.

## GO-ERR-03 — Sentinel para identidade, tipo para dados; compare com `Is/As`

**Regra:** `var ErrNotFound = errors.New("not found")` quando o chamador só
precisa reconhecer o caso; tipo de erro com campos quando precisa reagir a
dados. Comparação sempre via `errors.Is`/`errors.As`, nunca `==` em erro
envolvido nem comparação de string.
**Porquê:** wrap quebra `==` e string é contrato invisível que qualquer
refactor de mensagem rompe.

```go
if errors.Is(err, ErrNotFound) { /* cria ou responde 404 */ }
var declined *CardDeclinedError
if errors.As(err, &declined) { /* usa declined.Reason */ }
```

**Fonte:** [Go blog — Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors); [Uber](https://github.com/uber-go/guide/blob/master/style.md), § Error Types.

## GO-ERR-04 — Mensagem de erro minúscula, sem pontuação final, sem prefixo redundante

**Regra:** `errors.New("invoice already paid")`, não `"Invoice already
paid."` nem `"failed to pay invoice: invoice already paid"`. A mensagem será
embutida em contexto maior por quem envolver.
**Porquê:** erro é fragmento de frase na mão do chamador; maiúscula e ponto
final quebram a composição, e "failed to" empilhado em cada camada vira
gagueira no log.

**Fonte:** [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments), § Error Strings; [Uber](https://github.com/uber-go/guide/blob/master/style.md), § Error Wrapping.

## GO-ERR-05 — Erro é valor: sem `panic` em biblioteca, sem `log.Fatal` fora da borda

**Regra:** código reutilizável retorna erro; `panic` só para invariante
impossível do programador (bug), nunca para entrada inválida ou falha de
dependência. `log.Fatal`/`os.Exit` só em `main`.
**Porquê:** panic rouba do chamador a decisão de recuperar, repetir ou
degradar; biblioteca que mata o processo não é reutilizável.

```go
// ruim em lib: if cfg == nil { panic("cfg nil") }
// bom: if cfg == nil { return ErrMissingConfig }
```

**Fonte:** [Effective Go](https://go.dev/doc/effective_go), § Panic; [Uber](https://github.com/uber-go/guide/blob/master/style.md), § Don't Panic.

## GO-ERR-06 — Erro ignorado é decisão escrita, não descuido

**Regra:** todo retorno de erro é tratado ou descartado explicitamente com
`_ =` **e** um porquê quando não for óbvio (ex.: `Close` após leitura
completa). O linter (`errcheck` com `check-blank`) cobra a decisão.
**Porquê:** `_` silencioso e erro esquecido são indistinguíveis na revisão;
a escrita explícita separa intenção de acidente.

```go
_ = resp.Body.Close() // corpo já drenado; erro aqui não muda o resultado
```

**Fonte:** [Effective Go](https://go.dev/doc/effective_go), § Errors; config `.golangci.yml` do spec-vet (`errcheck`).
