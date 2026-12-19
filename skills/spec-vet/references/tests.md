# Referência Go — testes

Cards curtos, lidos sob demanda. Teste é o contrato executável da spec: nome
de teste é critério de aceitação, não enfeite.

## GO-TEST-01 — Nome do teste é a aceitação: `TestX_WhenY_ReturnsZ`

**Regra:** cada critério da spec vira um teste (ou subteste) com nome que diz
cenário e resultado esperado: `TestCharge_WhenCardDeclined_ReturnsErrCardDeclined`.
Nome de teste e de subteste em inglês, como todo identificador (GO-NAME-07),
salvo convenção consistente do repositório.
Nome que não diz o esperado (`TestCharge2`, `TestChargeWorks`) não é
aceitação.
**Porquê:** quando o teste falha no CI meses depois, o nome é a primeira
explicação do que quebrou; e a lista de nomes é a spec conferível sem abrir
arquivo nenhum.

**Fonte:** política do spec-vet (núcleo, aceitação como nomes de testes); [Go blog — Using Subtests and Sub-benchmarks](https://go.dev/blog/subtests).

## GO-TEST-02 — Table-driven com subtestes nomeados pelo caso

**Regra:** casos da mesma função em tabela, cada um com `name` de domínio e
`t.Run(name, …)`; caso que precisa de setup muito diferente vira teste
próprio, não um `if` dentro da tabela.
**Porquê:** tabela deixa o caso novo custar 3 linhas e o nome do subteste
aponta o caso que falhou; tabela com lógica condicional vira programa dentro
do teste.

```go
tests := []struct{ name string; amount Money; wantErr error }{
    {name: "zero amount", amount: 0, wantErr: ErrInvalidAmount},
}
for _, tt := range tests { t.Run(tt.name, func(t *testing.T) { /* … */ }) }
```

**Fonte:** [Go wiki — Table Driven Tests](https://go.dev/wiki/TableDrivenTests); [Google Go Style Guide — Best Practices](https://google.github.io/styleguide/go/best-practices.html), § Tests.

## GO-TEST-03 — Falha diz `got`/`want` com contexto; helper chama `t.Helper()`

**Regra:** mensagem de falha mostra entrada, obtido e esperado
(`Charge(amount=0) = %v, want %v`); função auxiliar de teste começa com
`t.Helper()` para a linha reportada ser a do teste, não a do helper (o linter
`thelper` cobra).
**Porquê:** teste que falha sem dizer o quê obriga a reproduzir localmente o
que o CI já sabia.

**Fonte:** [Google Go Style Guide — Decisions](https://google.github.io/styleguide/go/decisions.html), § Test failures; linter `thelper` na config do spec-vet.

## GO-TEST-04 — Fake simples antes de mock; teste comportamento, não implementação

**Regra:** dependência substituível por struct fake com campos de resposta e
registro de chamadas; mock gerado só quando a superfície é grande demais para
fake manual. Asserção sobre resultado observável, não sobre ordem de chamadas
internas — salvo quando a ordem *é* o contrato (ex.: idempotência).
**Porquê:** teste acoplado à implementação quebra em refactor inocente e
passa em mudança de comportamento — exatamente o contrário do que se quer.

**Fonte:** [Google Go Style Guide — Best Practices](https://google.github.io/styleguide/go/best-practices.html), § Tests / Test doubles.

## GO-TEST-05 — Limpeza com `t.Cleanup`; paralelismo só com isolamento real

**Regra:** recurso de teste se libera com `t.Cleanup`, não com `defer` solto
em helper; `t.Parallel()` só quando o teste não compartilha estado mutável
(global, banco, arquivo, variável de ambiente) — paralelismo com estado
compartilhado é flakiness programada.
**Porquê:** `t.Cleanup` roda mesmo com `t.Fatal` no meio e na ordem inversa;
teste flaky treina o time a ignorar CI vermelho.

**Fonte:** [pkg.go.dev/testing](https://pkg.go.dev/testing#T.Cleanup); [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md), § Test Tables.
