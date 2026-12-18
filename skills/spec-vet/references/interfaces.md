# Referência Go — interfaces

Cards curtos, lidos sob demanda. Interface é decisão de contrato: nasce de
necessidade do consumidor, não de simetria com a implementação.

## GO-IFACE-01 — Interface pequena, definida no consumidor

**Regra:** quem usa declara a interface com só os métodos que usa
(`type charger interface { Charge(...) }` no pacote que cobra); quem
implementa exporta o tipo concreto. Interface de um método é comum e boa.
**Porquê:** interface no produtor vira espelho da struct e acopla todo mundo
ao pacote errado; no consumidor, ela documenta exatamente a dependência e
facilita fake em teste.

**Fonte:** [Effective Go](https://go.dev/doc/effective_go), § Interfaces; [Google Go Style Guide — Best Practices](https://google.github.io/styleguide/go/best-practices.html), § Interfaces.

## GO-IFACE-02 — Aceite interface, retorne tipo concreto (com nuance)

**Regra:** parâmetro como interface quando há mais de uma implementação real
ou fake de teste; retorno como tipo concreto, salvo quando o retorno *é* um
contrato com implementações intercambiáveis (`io.Reader`, `error`). Não crie
interface "para o futuro" com uma implementação só e nenhum fake.
**Porquê:** interface prematura congela a forma errada e cobra indireção sem
benefício; retorno concreto deixa o chamador usar tudo que o tipo oferece.

**Fonte:** [Google Go Style Guide — Best Practices](https://google.github.io/styleguide/go/best-practices.html), § Interfaces; [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md), § Interfaces.

## GO-IFACE-03 — Conformidade com interface se verifica em compilação

**Regra:** quando um tipo existe para satisfazer uma interface conhecida,
declare `var _ Charger = (*StripeCharger)(nil)` perto do tipo.
**Porquê:** sem a declaração, a quebra de assinatura só aparece onde o tipo é
usado como interface — longe da mudança que causou; com ela, o compilador
aponta o arquivo certo na hora.

**Fonte:** [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md), § Verify Interface Compliance.

## GO-IFACE-04 — Cuidado com `nil` dentro de interface e com embedding em struct pública

**Regra:** nunca retorne ponteiro tipado `nil` como `error`/interface (a
interface não será `== nil`); retorne `nil` literal. Não embuta tipo em
struct pública só para reaproveitar método — embedding promove a API inteira
do embutido para o seu contrato.
**Porquê:** os dois são bugs clássicos de Go: o primeiro passa em todo
`if err != nil`, o segundo vaza método que você não queria prometer e quebra
compatibilidade ao removê-lo.

```go
// ruim: var e *MyError; return e  // interface não-nil com ponteiro nil
// bom:  return nil
```

**Fonte:** [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md), § Avoid Embedding Types in Public Structs; [Go FAQ](https://go.dev/doc/faq#nil_error).
