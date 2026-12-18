# Spec mínima — contrato de uma página antes do código

Núcleo agnóstico de linguagem do spec-vet. Posicionamento: **spec-first
curta e descartável** — a spec é andaime revisável antes do código, não fonte
da verdade eterna. Quem guarda o contrato depois da entrega é o teste, que
falha no CI em vez de apodrecer em silêncio como Markdown.

## Teto

Um arquivo, **≤ 1 página** (na prática, ~800 tokens). Se não coube, ou a
tarefa é grande demais para uma spec só (quebre em fatias verticais, cada uma
com a sua) ou a spec está descrevendo implementação, que não é o trabalho
dela.

## O que entra

Só comportamento observável e decisão cara de reverter:

1. **Contrato público** — assinaturas das APIs novas ou alteradas, na sintaxe
   da linguagem. É o artefato mais denso e menos ambíguo que existe: quem lê a
   assinatura já sabe metade do comportamento.
2. **Semântica de erro** — quais erros existem, como o chamador os distingue,
   o que é retryable e o que não é.
3. **Concorrência e ciclo de vida** — dono de cada tarefa/goroutine/thread,
   cancelamento de onde até onde, o que pode bloquear e por quanto tempo.
4. **Invariantes e limites** — idempotência, ordenação, timeouts, tamanhos
   máximos, o que nunca pode acontecer.
5. **Fora de escopo explícito** — a linha que mais economiza retrabalho.
   Escreva o que a tarefa *não* faz, principalmente o que um leitor apressado
   presumiria que ela faz.
6. **Aceitação como nomes de testes** — cada critério de aceitação é o nome
   de um teste que será escrito (ex.: `TestInvoice_WhenTaxRateMissing_ReturnsErrTaxRate`).
   A spec vira o índice; o contrato executável é o teste.

## O que não entra

- Estrutura interna, helpers, ordem de implementação, escolha de algoritmo
  reversível — isso é o código, e o código se revisa no diff.
- Repetição do que o repositório já documenta (convenções, glossário, ADR).
  Referencie, não copie: cópia diverge.
- Transcrição do grill. Decisão entra como linha de decisão; premissa
  assumida entra marcada como premissa (veja `grill.md`).

Regra de bolso: **se reverte num PR pequeno sem quebrar consumidor, não merece
linha de spec** — assim como não merecia pergunta no grill.

## Template

```markdown
# Spec: <tarefa em uma frase>

## Contrato
<assinaturas públicas novas/alteradas>

## Erros
<sentinelas/tipos, como distinguir, o que é retryable>

## Concorrência e ciclo de vida
<donos, cancelamento, bloqueios, timeouts>

## Invariantes e limites
<idempotência, ordenação, tetos>

## Fora de escopo
- <o que esta tarefa não faz>

## Aceitação (nomes de testes)
- TestX_QuandoY_RetornaZ
- TestX_QuandoW_FalhaComErrQ
```

Seções sem conteúdo são omitidas, não preenchidas com "N/A" — spec de tarefa
simples pode ter só Contrato, Fora de escopo e Aceitação.

## Fast lane: quando não há spec

Bugfix com reprodução em teste, refactor sem mudança de comportamento,
mudança interna reversível, spike descartável, diff revisável de uma sentada:
**sem grill e sem spec**. O contrato é o teste que falha antes e passa depois.
A skill declara em voz alta que pulou e por quê ("pulando grill e spec:
bugfix com reprodução em `TestX`") — pular em silêncio parece esquecimento;
pular declarando é método.

## Plugável, não um framework novo

Se o projeto já usa uma ferramenta de SDD, escreva **dentro dos artefatos
dela** em vez de criar um arquivo concorrente:

- **GitHub Spec Kit** — a spec mínima alimenta o `spec.md` da feature; o
  grill acontece antes, sobre decisões de engenharia, e o `clarify` da
  ferramenta continua servindo para lacunas do documento.
- **OpenSpec** — decisões e fora de escopo vão para o `proposal.md`; a
  aceitação vira cenário do delta spec.
- **Kiro** — contrato e invariantes alimentam `requirements.md`/`design.md`.

Detecte o que existe na inspeção do repositório. Sem ferramenta nenhuma, um
`spec.md` ao lado da tarefa (ou na descrição do PR) basta. O diferencial do
spec-vet não é ter spec — é a entrevista de decisões *antes* dela, com teto, e
a aceitação executável *depois* dela.

## Depois da entrega

- Spec-first assumido: entregue o código e os testes, a spec pode ser
  arquivada junto ao PR ou descartada. Não a mantenha sincronizada por
  obrigação — spec mantida sem leitor vira mentira com carimbo de verdade.
- Se o comportamento mudar depois, quem manda é o teste de aceitação: mude o
  teste no mesmo PR da mudança, com a decisão registrada na descrição.
- Decisão que passar no gate triplo (difícil de reverter + surpreendente +
  trade-off real) vira ADR (veja `grill.md`); o resto morre com a spec, sem
  custo.
