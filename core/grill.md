# Grill capado — exceção, não padrão; proibido fabricar requisito

Núcleo agnóstico de linguagem do spec-vet. A skill de cada linguagem define
*quais* decisões valem pergunta; este arquivo define *como* perguntar — e,
principalmente, quando **não** perguntar.

> **Crédito.** Entrevistar o plano como árvore de decisões, com recomendação
> anexada e fato separado de decisão, é inspirado nas skills `grilling` e
> `grill-with-docs` de [Matt Pocock](https://github.com/mattpocock/skills)
> (MIT). A adaptação é deliberada: a entrevista original é sem teto
> ("relentless"); aqui fast lane é o padrão e o grill tem teto duro.

## Princípio

**Fast lane é o padrão** (0 perguntas, sem spec): tudo que não cria/muda
contrato público nem decisão cara de reverter. Grill só se as duas condições
valem: (a) a resposta muda assinatura pública, semântica de erro,
persistência/idempotência ou concorrência; **e** (b) chutar errado quebra
consumidor ou exige migração. Na dúvida, fast: o reversível se corrige no
review, e cerimônia maior que o diff é defeito da skill, não do usuário.

## Tetos (teto não é meta)

| Porte | Perguntas | Quando |
|---|---|---|
| Fast lane (padrão) | **0** | Sem contrato novo nem decisão cara de reverter. |
| Normal | **≤ 5, esperado 0–2** | Há decisão de contrato de verdade. |
| Arquitetural/API pública | 9–12, só com opt-in | Usuário pede "grilling completo". |

A lista de temas perguntáveis é checklist de risco, não menu a percorrer.
Grill de 1 pergunta é completo se só há uma decisão cara. Teto atingido com
decisão cara ainda aberta: **pare e pergunte** — não assuma justamente o que
o grill protege. Premissa assumida (≤3) só para o reversível.

## Não fabricar requisito

Cursor, clamp, limite, sentinel, idempotência, ordenação configurável, página
vazia vs. erro: nada disso nasce da entrevista. Só entra se o pedido ou o
repositório já têm — ou se vira pergunta explícita com o custo dito.
**Recomendação anexada é a opção mais simples e reversível** que resolve
(offset antes de cursor, erro do repo antes de sentinel novo), não a mais
completa em abstrato: quem aceita tudo sem ler recebe o sistema menor, não o
maior. Aceitação/teste também não inventa contrato que o pedido não tinha.

## Fatos não são perguntas; formato

Busque no repositório antes: versão, layout, convenções (inclusive paginação
e erro existentes), glossário, spec, lint. Padrão existente é o default de
toda decisão reversível. Formato de uma linha, recomendação simples anexada:
`Q1. <pergunta> → recomendo: <opção simples>`. "Sim" aceita; "decide você" é
válido; 3 aceites seguidos sem discussão encerram o grill. Nunca pergunte o
que você vai ignorar, nem o que se mede (benchmark) ou se prototipa
(assinatura compilável de 5 linhas). Saída é decisão registrada em ≤3 linhas
na spec/entrega, nunca transcrição.

## Glossário preguiçoso (com idioma resolvido)

`GLOSSARY.md` só com termo recorrente ou conflito real. O glossário pode ser
no idioma do time, mas registra o identificador **no idioma do código**:

```markdown
- **Fatura** → `Invoice` — documento de cobrança após o fechamento. _Avoid_: nota, boleto.
```

Quem entra no código é `Invoice`; termo do glossário não autoriza
identificador em português em repo inglês, nem vice-versa.

## ADR com gate triplo

Só quando difícil de reverter **e** surpreendente sem contexto **e** trade-off
real: três frases (contexto, decisão, consequência) em `docs/adr/`. Fora do
gate, a decisão vive na spec curta e morre com ela.
