# Spec curta — só com contrato novo, ≤15 linhas

Núcleo agnóstico do spec-vet. Spec é andaime descartável antes do código;
quem guarda o contrato depois é o teste. **Sem contrato novo, sem spec** —
fast lane é o padrão e não precisa se declarar.

## Teto e gatilho

Só quando houve grill ou há API pública nova/alterada. **≤15 linhas**
(~300 tokens). Regra anti-cerimônia: **se a spec ficaria maior que o diff,
não há spec.** Se não coube em 15 linhas, ou a tarefa é grande (quebre em
fatias) ou a spec está descrevendo implementação/requisito fabricado — corte.

## O que entra (só o que foi decidido)

- **Contrato público** — assinaturas novas/alteradas, na sintaxe da linguagem.
- **Erros que o chamador distingue** — só os que algum chamador trata hoje;
  sentinel novo sem `errors.Is` de ninguém não entra.
- **Fora de escopo** — 1–3 bullets do que um leitor presumiria que entra.
- **Aceitação como nomes de testes** — **≤3 testes principais**; caso de
  borda só se for contrato decidido no grill. Teste não inventa requisito.

Concorrência/invariantes só em uma linha, se forem decisão cara de reverter.
Seção sem decisão não existe (sem "N/A", sem repetir o que o repo documenta,
sem transcrição do grill). Estrutura interna, helper, algoritmo reversível:
é o código, revisa-se no diff.

```markdown
# Spec: listar pedidos de um cliente
Contrato: `ListByCustomer(ctx, customerID, page) (Page, error)`; segue a
paginação offset já usada no pacote `orders`.
Erros: cliente sem pedidos → página vazia, nil (decidido no grill).
Fora de escopo: filtros, ordenação configurável, total de pedidos.
Aceitação: TestListByCustomer_FirstPage_ReturnsNewestFirst,
TestListByCustomer_CustomerWithoutOrders_ReturnsEmptyPage
```

## Plugável e descartável

SDD já usado no projeto (Spec Kit/OpenSpec/Kiro): escreva no artefato dele,
sem arquivo concorrente. Depois da entrega, arquive com o PR ou descarte;
não mantenha sincronizada nem anexe inteira à entrega (decisões em ≤3
linhas bastam). Mudou o comportamento, quem manda é o teste de aceitação.
Decisão no gate triplo vira ADR (ver `grill.md`); o resto morre com a spec.
