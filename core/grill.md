# Grill capado — entrevista de decisões com teto

Núcleo agnóstico de linguagem do spec-vet. A skill de cada linguagem
(hoje `skills/spec-vet/SKILL.md`, a skill Go) define *quais* decisões valem pergunta naquela
linguagem; este arquivo define *como* perguntar.

> **Crédito.** A ideia de entrevistar o plano como uma árvore de decisões —
> perguntar só o que já pode ser perguntado, sempre com uma recomendação
> anexada, separando fato de decisão — é inspirada nas skills `grilling` e
> `grill-with-docs` de [Matt Pocock](https://github.com/mattpocock/skills)
> (MIT). O texto aqui é próprio e a adaptação é deliberada: a entrevista
> original é propositalmente sem teto ("relentless"); a do spec-vet tem teto
> duro, porque entrevista longa custa token e atenção do usuário — exatamente
> o que esta skill promete economizar.

## Princípio

Pergunta boa é a que evita retrabalho caro. Se a resposta errada se corrige
num PR pequeno sem quebrar consumidor, ela não merece pergunta: vira default
idiomático silencioso. Só entra no grill decisão que é **cara de reverter** ou
que **muda contrato** (assinatura pública, semântica de erro, cancelamento,
persistência, idempotência, compatibilidade).

## Tetos por porte da tarefa

| Porte | Perguntas | Quando |
|---|---|---|
| Pequena / fast lane | **0** | Bugfix com reprodução, refactor sem mudança de comportamento, mudança interna reversível, spike descartável. |
| Normal | **≤ 5 no total, ≤ 2 rodadas** | Feature ou alteração com alguma decisão de contrato. |
| Arquitetural / API pública | 9–12, **só com opt-in explícito** | O usuário pede "grilling completo" (o modo relentless). Nunca é o padrão. |

Teto atingido **não bloqueia**: registre no máximo 3 premissas assumidas, em
bullets curtos, e prossiga. Premissa registrada é revisável; pergunta infinita
não é.

## Fatos não são perguntas

Antes de perguntar qualquer coisa, busque no repositório: versão da linguagem,
layout, convenções de erro/log/teste, glossário, spec existente, config de
lint. Fato que o código responde e vira pergunta é desperdício duplo — de
token e da paciência de quem responde. Pergunte apenas **decisões**: aquilo
que o repositório não pode responder porque ainda não foi decidido.

## Formato

Uma linha por pergunta, recomendação sempre anexada, formulada para um "sim"
aceitar:

```
Q1. Erro de validação vira sentinel exportado ou tipo com campos? → recomendo: sentinel + wrap com contexto; tipo só se o chamador precisar reagir a campos.
Q2. A operação precisa ser idempotente em retry? → recomendo: sim, chave de idempotência no request.
```

Regras do formato:

- **Recomendação é o default idiomático**, não uma opinião solta: quem aceita
  tudo sem ler ainda recebe o comportamento padrão sensato.
- **"Decide você" é resposta válida**, sem penalidade nem insistência. Registre
  a decisão tomada e siga.
- **Antídoto contra passividade:** se o usuário aceitar 3 recomendações
  seguidas sem discutir, encurte — assuma os defaults restantes como premissas
  e encerre o grill. Entrevista em que ninguém discorda de nada não está
  extraindo decisão nenhuma.
- **Rodadas, não pingue-pongue:** agrupe as perguntas cuja resposta não
  depende de outra resposta pendente (a "fronteira" da árvore de decisões).
  A segunda rodada só existe se a primeira abriu decisão nova de verdade.
- **Nunca pergunte o que você vai ignorar.** Se a resposta não muda a spec nem
  o código, a pergunta é cerimônia.

## Saída do grill

A saída é **decisão registrada na spec** (e o que ficou fora de escopo), nunca
transcrição da conversa. Transcrição é token morto: ninguém relê, e ela apodrece
junto com o contexto. Cada resposta vira uma linha de decisão; cada premissa
assumida vira um bullet marcado como premissa.

## O que não se resolve perguntando

Alguma dúvida não é decisão, é desconhecimento — e conversa não resolve:

- **Performance:** meça (benchmark, profile). Não pergunte "precisa ser rápido?"
  sem número; proponha o orçamento e meça contra ele.
- **Forma de API:** esboce a assinatura compilável e mostre o uso. Um esboço de
  5 linhas decide mais que 3 perguntas abstratas.
- **Comportamento de dependência externa:** leia a documentação ou rode um
  spike descartável.

Nesses casos, prototipe primeiro e volte ao grill só com o que restar de
decisão.

## Glossário preguiçoso

Crie `GLOSSARY.md` **só** se houver termo de domínio repetido ou conflito real
de nomes no projeto. Formato mínimo, uma linha por termo:

```markdown
- **Fatura** — documento de cobrança emitido após o fechamento do ciclo. _Avoid_: nota, boleto, invoice.
```

O termo canônico do glossário é o nome usado no código; sinônimo da lista
`_Avoid_:` não entra em identificador novo. Em repositório pequeno, uma seção
curta no arquivo de instruções do projeto cumpre o mesmo papel — não crie
arquivo novo por reflexo.

## ADR com gate triplo

Registre um ADR (Architecture Decision Record) em `docs/adr/` **só** quando as
três condições valerem ao mesmo tempo:

1. a decisão é **difícil de reverter**;
2. ela seria **surpreendente** para quem ler o código sem contexto;
3. houve **trade-off real** — uma alternativa razoável foi rejeitada.

Template de três frases: contexto, decisão, consequência. É o ADR que guarda o
"porquê estrutural" — para esse porquê não precisar morar em comentário de
código (veja `comments.md`). Fora do gate, a decisão vive na spec da tarefa e
morre com ela, sem custo de manutenção.
