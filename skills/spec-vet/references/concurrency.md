# Referência Go — concorrência e cancelamento

Cards curtos, lidos sob demanda. Cancelamento e ownership são decisão de
contrato: entram no grill e na spec, não se improvisam no código.

## GO-CONC-01 — `context.Context` é o primeiro parâmetro e nunca mora em struct

**Regra:** `func Charge(ctx context.Context, ...)`; não armazene `ctx` em
campo de struct nem passe `context.Background()` no meio da pilha para
"resolver" um cancelamento inconveniente.
**Porquê:** contexto guardado congela o ciclo de vida da primeira chamada e
vaza para as seguintes; `Background()` no meio quebra o cancelamento que o
chamador pediu — a goroutine continua trabalhando para ninguém.

**Fonte:** [Go blog — Go Concurrency Patterns: Context](https://go.dev/blog/context); [Google Go Style Guide — Decisions](https://google.github.io/styleguide/go/decisions.html), § Contexts.

## GO-CONC-02 — Toda goroutine tem dono e condição de saída

**Regra:** quem dispara a goroutine sabe como ela termina: canal fechado,
`ctx.Done()`, `WaitGroup`/`errgroup` esperado por alguém. Goroutine sem dono
é vazamento esperando um deploy para aparecer.
**Porquê:** goroutine órfã segura memória, conexão e arquivo; sem dono,
ninguém recebe o erro dela nem espera o término no shutdown.

```go
g, ctx := errgroup.WithContext(ctx)
g.Go(func() error { return fetchPrices(ctx, ids) })
if err := g.Wait(); err != nil { return err }
```

**Fonte:** [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md), § Goroutines; [Effective Go](https://go.dev/doc/effective_go), § Goroutines.

## GO-CONC-03 — Quem escreve no canal é quem fecha

**Regra:** feche o canal no lado produtor, uma única vez; consumidor nunca
fecha canal que não criou. Para sinalizar parada, feche um canal `done`
separado ou cancele o contexto.
**Porquê:** fechar do lado errado causa panic de envio em canal fechado e
corrida entre produtores; a regra torna o fechamento auditável num lugar só.

```go
go func() {
    defer close(prices) // produtor fecha
    for _, id := range ids { prices <- fetch(id) }
}()
```

**Fonte:** [Effective Go](https://go.dev/doc/effective_go), § Channels; [Uber](https://github.com/uber-go/guide/blob/master/style.md), § Channel Size / Goroutines.

## GO-CONC-04 — Cancelamento propaga até a borda; timeout mora na borda

**Regra:** toda chamada bloqueante (rede, banco, fila) recebe o `ctx` do
chamador; timeout é definido por quem conhece o orçamento (handler, job),
com `context.WithTimeout` + `defer cancel()`, não escondido em cada camada.
**Porquê:** timeout em toda camada multiplica prazos imprevisíveis; sem
propagação, o cliente desiste e o servidor segue gastando recurso.

```go
ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
defer cancel()
resp, err := client.Do(req.WithContext(ctx))
```

**Fonte:** [Go blog — Context](https://go.dev/blog/context); linters `noctx`/`contextcheck` na config do spec-vet.

## GO-CONC-05 — Canal com buffer só com tamanho justificado

**Regra:** canal sem buffer por padrão; buffer de 1 para sinalização/resultado
único; buffer maior exige comentário de porquê (rajada conhecida, desacoplar
produtor lento) e número derivado de algo real.
**Porquê:** buffer grande sem justificativa esconde backpressure: o sistema
parece rápido até a fila encher e falhar de uma vez, sem sinal prévio.

**Fonte:** [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md), § Channel Size Is One or None.
