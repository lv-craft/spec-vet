# Exemplo 04 — smoke test de ponta a ponta

O fluxo inteiro da skill (`skills/spec-vet/SKILL.md`) executado numa tarefa
pequena real, com as saídas verdadeiras coladas. Não é eval: é um teste de
fumaça de que triagem → grill → spec → código → check → entrega fecha sem
cerimônia extra. Nenhum número aqui prova qualidade; prova só que rodou.

**Pedido simulado:** "preciso de uma função que calcule o desconto
progressivo de um pedido: sem desconto até R$ 100, 5% na faixa seguinte e
10% acima de R$ 500".

## 0. Triagem

Tarefa **normal** (não é fast lane): API pública nova com decisões de
contrato caras de reverter (unidade monetária, semântica das faixas,
arredondamento, erro). Grill capado + spec mínima.

## 1. Inspeção

Repositório vazio para este exemplo: sem `go.mod` prévio, sem convenção de
erro/log/teste, sem `.golangci.yml`, sem glossário. Nada a perguntar sobre
fatos — as perguntas são só de decisão.

## 2. Grill capado (5 perguntas, teto usado inteiro)

Cada pergunta com recomendação; as respostas abaixo são **assumidas e
declaradas** (num uso real, viriam do usuário; aqui o smoke test as fixa
para o fluxo ser reproduzível):

- Q1. Unidade monetária: centavos `int64` ou `float64` em reais? →
  recomendo: centavos `int64` (float em dinheiro é bug adiado).
  **Assumido: centavos.**
- Q2. As faixas incidem sobre o total ou só sobre a parcela dentro de cada
  faixa (marginal)? → recomendo: marginal, que é o que "progressivo"
  significa e evita salto de desconto no limite. **Assumido: marginal.**
- Q3. Arredondamento de fração de centavo: truncar ou meio-para-cima, por
  faixa ou uma vez no total? → recomendo: meio-para-cima, uma vez no total.
  **Assumido: meio-para-cima no total.**
- Q4. Subtotal negativo: erro sentinel ou clamp para zero? → recomendo:
  sentinel `ErrNegativeSubtotal` (negativo é bug de quem chama, não pedido).
  **Assumido: sentinel.**
- Q5. Retorna só o desconto ou o total já com desconto? → recomendo: só o
  desconto; quem chama decide como compor com frete/imposto.
  **Assumido: só o desconto.**

## 3. Spec mínima

**Contrato público** (pacote `pricing`):

```go
var ErrNegativeSubtotal error
func ProgressiveDiscount(subtotalCents int64) (discountCents int64, err error)
```

**Semântica:** faixas marginais — 0% até 10_000 centavos, 5% sobre a
parcela entre 10_001 e 50_000, 10% sobre a parcela acima de 50_000.
Arredondamento meio-para-cima, uma vez sobre o total. Subtotal negativo
retorna `ErrNegativeSubtotal` (comparável com `errors.Is`).

**Invariantes:** `0 ≤ desconto ≤ subtotal`; desconto monotônico no
subtotal; sem estado, sem goroutine, sem log (função pura).

**Fora de escopo:** cupom, frete, imposto, múltiplas moedas, persistência,
configuração das faixas em runtime.

**Aceitação (nomes de testes):**

- `TestProgressiveDiscount_QuandoSubtotalAbaixoDaPrimeiraFaixa_RetornaZero`
- `TestProgressiveDiscount_QuandoSubtotalNaSegundaFaixa_DescontaSoAParcela`
- `TestProgressiveDiscount_QuandoFracaoDeCentavo_ArredondaMeioParaCima`
- `TestProgressiveDiscount_QuandoSubtotalNegativo_RetornaErrNegativeSubtotal`

## 4. Código

[`pricing.go`](pricing.go) e [`pricing_test.go`](pricing_test.go) neste
diretório. Nomes de domínio (`subtotalCents`, `firstTierLimitCents`), godoc
nos símbolos exportados, um comentário interno de porquê (arredondar uma vez
só) e nenhum comentário de narração.

## 5. Check mecânico (saídas reais, go1.25.5)

`go vet ./...` — sem achados. `go test -v ./...`:

```
=== RUN   TestProgressiveDiscount_QuandoSubtotalAbaixoDaPrimeiraFaixa_RetornaZero
--- PASS: TestProgressiveDiscount_QuandoSubtotalAbaixoDaPrimeiraFaixa_RetornaZero (0.00s)
=== RUN   TestProgressiveDiscount_QuandoSubtotalNaSegundaFaixa_DescontaSoAParcela
=== RUN   TestProgressiveDiscount_QuandoSubtotalNaSegundaFaixa_DescontaSoAParcela/meio_da_faixa
=== RUN   TestProgressiveDiscount_QuandoSubtotalNaSegundaFaixa_DescontaSoAParcela/limite_da_faixa
=== RUN   TestProgressiveDiscount_QuandoSubtotalNaSegundaFaixa_DescontaSoAParcela/acima_da_faixa_soma_as_parcelas
--- PASS: TestProgressiveDiscount_QuandoSubtotalNaSegundaFaixa_DescontaSoAParcela (0.00s)
    --- PASS: TestProgressiveDiscount_QuandoSubtotalNaSegundaFaixa_DescontaSoAParcela/meio_da_faixa (0.00s)
    --- PASS: TestProgressiveDiscount_QuandoSubtotalNaSegundaFaixa_DescontaSoAParcela/limite_da_faixa (0.00s)
    --- PASS: TestProgressiveDiscount_QuandoSubtotalNaSegundaFaixa_DescontaSoAParcela/acima_da_faixa_soma_as_parcelas (0.00s)
=== RUN   TestProgressiveDiscount_QuandoFracaoDeCentavo_ArredondaMeioParaCima
--- PASS: TestProgressiveDiscount_QuandoFracaoDeCentavo_ArredondaMeioParaCima (0.00s)
=== RUN   TestProgressiveDiscount_QuandoSubtotalNegativo_RetornaErrNegativeSubtotal
--- PASS: TestProgressiveDiscount_QuandoSubtotalNegativo_RetornaErrNegativeSubtotal (0.00s)
PASS
ok  	specvet/examples/smoketest	0.004s
```

Harness de métricas do eval sobre o código gerado
(`cd eval/harness && go run . ../../examples/04-smoke-test`):

```
../../examples/04-smoke-test/pricing.go
  linhas: total=37 brancas=7 LOC=19
  comentários: total=11 (doc exportado=6, não-doc=5) inline=3
  densidade/100 LOC: total=57.9 não-doc=26.3 inline=15.8
  identificadores=32 genéricos=0 (0.0/100 identificadores)
  símbolos exportados=2 [ErrNegativeSubtotal ProgressiveDiscount]
```

Leitura honesta do número: zero nomes genéricos, mas a densidade de
comentário é alta porque o arquivo tem só 19 LOC e 6 das 11 linhas de
comentário são godoc obrigatório de símbolo exportado — métrica sem
contexto engana, e é por isso que o eval combina número com revisão cega.

`golangci-lint` **não rodou** neste smoke test: o binário não estava
instalado no ambiente. A config curada (`.golangci.yml` na raiz) foi
validada separadamente com a v2.16.0; aqui o check foi `go vet` + testes,
como a própria skill prevê na degradação.

## 6. Entrega com evidência

- Diff: `pricing.go` (37 linhas), `pricing_test.go` (58 linhas), `go.mod`.
- Decisões: as 5 do grill acima, todas assumidas e declaradas.
- Fora de escopo: cupom, frete, imposto, moedas, faixas configuráveis.
- Testes: 4 testes de aceitação da spec, todos passando (saída acima).
- Lint: não rodou (binário ausente) — declarado, não escondido.
- Divergência com convenção do repositório: nenhuma (repositório vazio).
