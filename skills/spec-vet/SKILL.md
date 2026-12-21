---
name: spec-vet
description: "Escreve, corrige e revisa código Go com o menor diff que resolve: fast lane por padrão (0 perguntas, sem spec), grill só para decisão de contrato cara de reverter (teto de 5; o esperado é 0–2), spec curta só quando há contrato novo, nomes de domínio em inglês sem repetir contexto, orçamento TOTAL de comentários (godoc incluído) medido por script no diff e check mecânico (go vet, testes, golangci-lint). Use ao implementar, corrigir ou refatorar código Go, criar feature/endpoint/handler, quando pedirem spec, grill, entrevista ou SDD, review de diff, ou melhorar código gerado por IA verboso/comentado demais. Não use para outras linguagens."
license: MIT
compatibility: "Requer Go 1.22+ para compilar e testar; golangci-lint v2 é opcional e só alimenta o check mecânico (sem ele, o fluxo degrada para go vet + testes)."
metadata:
  version: "0.2.0"
  project: "spec-vet"
---

# spec-vet — Go

Objetivo, nesta ordem: **(1) o menor diff que resolve, (2) nomes que dispensam
comentário, (3) comentário raro.** Cerimônia (grill, spec, relatório) é custo:
só entra se evitar retrabalho maior que ela. Orçamento calibrado para código
de aplicação; biblioteca pública segue a convenção do próprio repo.

**Precedência:** convenção do repositório > padrão do time > esta skill >
Uber/Google Go Style Guide > Effective Go. Regra da skill que contradiz o
repositório perde **em silêncio** — sem pedido de desculpas na entrega.
Declare divergência só quando ela muda comportamento visível ao revisor.

## 0. Triagem — fast lane é o padrão, cerimônia é a exceção

- **Fast lane (padrão; 0 perguntas, sem spec):** tudo que não cria nem muda
  contrato público nem decisão cara de reverter — bugfix, refactor, feature
  interna, endpoint que segue padrão existente do repo. Não declare que pulou;
  pular é o normal. O contrato é o teste.
- **Grill + spec curta:** só se houver decisão que, errada, quebra consumidor,
  exige migração ou congela API pública. Na dúvida entre fast e normal, fast:
  decisão reversível se corrige no review.
- **Arquitetural/API pública:** grill estendido (9–12) só com pedido explícito
  de "grilling completo".

Regra de bolso anti-cerimônia: **se a spec ficaria maior que o diff, não há
spec. Se a entrega ficaria maior que o diff, encurte a entrega.**

## 1. Inspect — fatos vêm do repositório, nunca de pergunta

Uma passada curta: versão do Go, layout, idioma, convenções, `.golangci.yml`,
código vizinho. Fato que o repo responde não vira pergunta. Padrão existente
é o default de qualquer decisão reversível.

## 2. Grill — teto 5, esperado 0–2, proibido fabricar requisito

- Pergunte só se **as duas** condições valem: (a) a resposta muda assinatura,
  semântica de erro, persistência/idempotência ou concorrência; **e** (b) chutar
  errado quebra consumidor ou exige migração. Assinatura interna, nome,
  helper, generics vs. interface em código interno: default silencioso.
- A lista de temas (erro, `ctx`, goroutine, interface, persistência, hot path)
  é checklist de risco, **não menu**: teto é teto, não meta. Grill de 1
  pergunta é grill completo se só há uma decisão cara.
- **Não invente requisito:** cursor, clamp, limite, sentinel, idempotência só
  entram se o pedido ou o repo já os têm, ou como pergunta com o custo dito.
  Recomendação é sempre a **opção mais simples e reversível**.
- Formato: `Q1. <pergunta> → recomendo: <opção simples>`. "Sim" aceita;
  "decide você" é válido. 3 aceites seguidos sem discussão: encerre.
- Teto atingido com decisão cara ainda aberta: **pare e pergunte** — não
  assuma justamente a decisão que o grill existe para proteger. Premissa
  assumida (≤3) só para o reversível.

## 3. Spec curta — só com contrato novo, ≤15 linhas

Só com grill ou API pública nova: assinaturas, erros distinguíveis, fora de
escopo (1–3 bullets), aceitação como nomes de testes (**≤3 principais**).
Sem seção vazia nem descrição de implementação. Não anexe a spec à entrega.

## 4. Código — simplicidade primeiro, invariantes depois

**Força de deleção (vale mais que qualquer card):**

- Antes de entregar, faça a **passada de deleção** sobre o próprio diff:
  tente apagar cada comentário, helper, interface, camada, sentinel, wrap,
  arquivo e símbolo exportado novo. O que o teste não sente falta, sai.
  Inline helper de um uso só; desexporte símbolo que só um pacote usa
  (exportar custa godoc e congela API).
- **Nada nasce sem chamador hoje:** sem interface para uma implementação
  (fake de teste **não** justifica interface — teste o comportamento pela
  borda real ou pelo tipo concreto), sem camada/port novo se o repo não tem
  a fronteira, sem sentinel se nenhum chamador faz `errors.Is` nele hoje,
  sem generics sem segundo tipo real, sem arquivo novo se cabe no vizinho.
- Wrap de erro **uma vez**, onde há contexto novo; repasse retorna `err` puro.
- Inflar o código para caber mais comentário no orçamento é defeito, não
  estratégia (ver §5: a taxa marginal é baixa de propósito).

**Invariantes Go** (detalhe nas references, só quando o tema aparece):
erros tratados uma vez (log **ou** return), `%w` com contexto novo, sentinel
para identidade/tipo para dados, mensagem minúscula; `ctx` primeiro parâmetro,
nunca em struct nem `Background()` no meio; toda goroutine com dono e saída;
interface pequena no consumidor **quando ela já se justifica** (segunda
implementação real ou fronteira existente do repo — no hexagonal do repo, o
port fica onde o repo põe, a skill não arbitra contra a arquitetura vigente);
zero value útil; `nil` vs. vazio consciente; pacote com nome curto de domínio,
`util`/`common`/`helpers` proibidos; não imponha arquitetura que o repo não tem.

**Idioma:** identificadores, pacotes, arquivos, testes, comentários e godoc
**em inglês por padrão**; repo novo nasce em inglês. Português só onde o repo
já o usa consistentemente (vence em silêncio) ou na borda do usuário final
(UI, bot, contrato publicado, schema aplicado). Não imite o português da
conversa nem desta skill. Misturar idiomas no mesmo pacote é defeito.

**Nomes** (`references/naming.md`): o **menor** nome que desambigua; contexto
conta (`total` dentro de `Invoice` basta). Sem stuttering (`config.Config`
pede renomear). Genérico banido só quando confunde no escopo; poucas linhas
toleram `i`, `err`, `ctx`. Initialisms em caixa alta (`userID`), receiver de
1–2 letras, sentinel `ErrX`. Glossário mapeia `Fatura → Invoice`; entra `Invoice`.

**Comentários — orçamento TOTAL, godoc dentro da conta**
(`references/comments.md`):

- **Interno: zero é o padrão.** Só porquê que o código não diz: restrição
  externa com fonte, invariante invisível, surpresa deliberada. Narração de
  linha **e de bloco**, repetição de nome/tipo, cabeçalho decorativo, código
  comentado: proibidos. "Razão da escolha" sozinha não basta — se ninguém
  questionaria a alternativa, não comente.
- **Godoc: 1 linha** por símbolo exportado não-trivial, dizendo o que a
  assinatura não diz (garantia, como falha). Segunda linha só para sentinel,
  concorrência/ownership ou zero-value não óbvio. Símbolo trivial
  (`Name()`, construtor óbvio, campo óbvio): **desexporte ou omita**; se a
  arquitetura/lint força exportar, 1 linha curta — e ela conta no orçamento.
  Godoc que repete o nome é proibido mesmo quando "obrigatório": ou acrescenta
  contrato, ou o símbolo não devia ser exportado.
- **Teto medido no diff** (script em `scripts/comment-budget.sh`, §5):
  comentários totais novos (godoc + interno + pacote + campo) **≤ 2 + 2/arquivo + 8% das
  linhas de código novas**; internos **≤ max(1, 2%)**. Teto é teto, não
  orçamento a gastar: a maioria dos diffs bons fica em metade disso ou menos.
  Estourar não se resolve com justificativa: apaga, desexporta ou inline até
  caber. Única exceção: restrição externa longa citada com fonte (link/issue)
  no próprio comentário.
- Sem lista de justificativa: reporte só o número (§6). Bloco `/* */` como
  comentário interno é proibido; use `//`.

**Logs/testes proporcionais:** `log/slog` na borda, uma vez, sem `Info` por
item em loop, nunca segredo/PII. Teste: nome é a aceitação
(`TestX_WhenY_ReturnsZ`, inglês), tabela só quando há casos da mesma função,
`got`/`want` na falha, comportamento e não implementação. Teste não inventa
contrato que o pedido não tinha.

## 5. Check mecânico — máximo 2 ciclos

1. `gofmt`/`goimports`, `go vet ./...`, testes afetados (declare o subconjunto).
2. **Orçamento de comentários, medido, não estimado:**
   `git diff -U0 <base> -- '*.go' | sh scripts/comment-budget.sh`
   (caminho relativo a esta skill; sem git, o script lê o diff do stdin).
   Saída `comments=… code=… budget=…` vai para a entrega. Exit ≠ 0 = apagar
   comentário/desexportar, não justificar.
3. `golangci-lint` com a config do repo, se houver. Sem config, ofereça a
   curada do spec-vet uma vez, sem impor nem copiar sem aceite. `//nolint` só
   com linter nomeado e motivo, nunca em massa.
4. Passada de deleção (§4) sobre o diff final: helper/interface/camada/
   comentário/símbolo exportado que ninguém sente falta sai agora.
5. Dois ciclos no máximo; se o segundo não fechar, pare e reporte com a saída.

## 6. Entrega enxuta — 4 itens, nada além

1. Resumo em 1–3 linhas + diffstat (arquivos, +/− linhas, símbolos exportados
   novos).
2. Número do orçamento: `comments=3 code=120 budget=13` (e internos, se >0).
3. Decisões do grill/premissas, **só se houve** (≤3 linhas); fora de escopo
   só se foi decidido no grill.
4. Testes/lint: comando + resultado resumido, ou por que não rodou.

Sem lista de justificativa de comentários, sem transcrição de spec, sem
declaração de divergência cosmética. Nunca afirme "testes passam" sem rodar.

## References sob demanda

Leia só o tema que a tarefa toca; o corpo basta para o comum.

| Arquivo | Leia quando |
|---|---|
| `references/errors.md` | vai criar sentinel/tipo de erro novo ou mudar semântica de erro |
| `references/concurrency.md` | há goroutine/canal novo ou mudança de cancelamento |
| `references/naming.md` | há termo de domínio em disputa ou pacote novo |
| `references/comments.md` | o orçamento estourou ou há godoc de API pública em revisão |
| `references/interfaces.md` | está prestes a criar interface nova |
| `references/tests.md` | teste além dos nomes de aceitação, ou fake/mock em discussão |
| `references/logging.md` | vai adicionar log novo |

**Instalação parcial (só este `SKILL.md`):** o corpo é autossuficiente e o
script de orçamento pode faltar — nesse caso conte com o comando equivalente
da reference de comentários se ela existir, ou conte à mão declarando os três
números. Não busque reference na rede nem interrompa a entrega para avisar da
instalação; mencione em uma linha, no máximo, se faltar algo que a tarefa pedia.

## Anti-padrões desta skill

- Cerimônia maior que o diff: grill/spec/relatório para tarefa reversível.
- Fabricar requisito no grill (cursor, clamp, sentinel, limite) que o pedido
  e o repo não tinham; recomendar a opção completa em vez da simples.
- Polimento uniforme: tudo documentado/testado/embrulhado no mesmo nível.
  Julgamento é decidir onde **não** gastar: trecho difícil comentado, resto pelado.
- Interface/camada/helper/sentinel/wrap sem chamador hoje; exportar para
  documentar; nome longo repetindo contexto; comentário defendido em vez de apagado.
- Estourar o orçamento e justificar; inflar código para comprar comentário;
  entregar sem o número medido.
- Identificador/comentário em português por imitação da conversa ou da skill.
- Calar linter com `//nolint` genérico; loop de check; evidência inventada.
