# Referência Go — interfaces (não nasça uma sem chamador)

Leia quando está prestes a criar interface nova. Interface é contrato e
indireção: nasce de necessidade de hoje, não de simetria nem de teste.

## GO-IFACE-01 — Fake de teste NÃO justifica interface

**Regra:** interface nova só com (a) segunda implementação real, ou (b)
fronteira que o repo já tem (no hexagonal vigente, o port fica onde o repo
põe — a skill não arbitra contra a arquitetura). Uma implementação + fake
que a própria skill mandou escrever é volta: teste o comportamento pela
borda real (handler, `httptest`, banco de teste) ou pelo tipo concreto com
dependência substituível por campo/função quando isso já existe.
**Porquê:** "nada de interface prematura" e "interface quando há fake" se
anulavam e a segunda sempre vencia: nascia interface para uma implementação,
justificada pelo teste inventado.

## GO-IFACE-02 — Quando ela existe: pequena, no consumidor, retorno concreto

**Regra:** quem usa declara só os métodos que usa; quem implementa exporta o
concreto. Aceite interface, retorne concreto (salvo retorno que *é* contrato
intercambiável, `io.Reader`/`error`). `var _ Charger = (*StripeCharger)(nil)`
só quando nenhuma atribuição existente já faz o compilador conferir — se o
tipo já é passado como a interface em algum lugar, a declaração é ruído.
Nunca retorne ponteiro tipado `nil` como `error`/interface; não embuta tipo
em struct pública só para reusar método.
