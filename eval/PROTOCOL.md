# spec-vet — protocolo de avaliação (pré-registro)

**Versão do protocolo:** 0.1 (rascunho para congelamento)
**Data de redação:** 17/12/2026
**Status:** pré-registro. Este documento deve ser commitado — junto com os enunciados
finais das tarefas, os prompts e as configurações de lint — **antes** da primeira
execução que conte para resultado. Enquanto os campos marcados com `PREENCHER`
existirem, o protocolo não está congelado e nenhum número produzido é resultado
publicável; é só teste de encanamento.

**Decisões já tomadas pelo mantenedor:** o eval é público desde o início; a
primeira onda de revisão cega é a comunidade brasileira de Go; MCP só entra na
v0.2, como condição nova comparada contra reruns contemporâneos das demais.

> **Correção registrada:** o documento de estratégia falava em
> "15 tarefas × 2 condições × 2 execuções = 90 runs". A conta correta com
> 2 execuções é 60. Este protocolo adota **3 execuções por célula**
> (15 × 2 × 3 = 90 runs na Fase 0), porque duas amostras por célula mal
> permitem enxergar a variância do modelo. Se o orçamento apertar, reduz-se
> para 2 execuções por emenda pública **antes** de rodar — nunca depois de
> ver resultado.

---

## 1. O que este eval é — e o que ele não promete

O spec-vet é uma skill que tenta fazer um agente escrever Go mais parecido com
o de um dev experiente: menos comentários narrando o óbvio, nomes de domínio em
vez de nomes genéricos, spec curta antes do código, perguntas só quando a
decisão é cara de reverter.

"Indistinguível de um sênior" é a **meta de desenho**, não uma promessa e não
um claim de marketing. Este eval existe para medir, com método público e dados
brutos abertos, o quanto a skill aproxima (ou não) o código gerado do código
humano — inclusive se a resposta for "pouco" ou "nada". Resultado modesto ou
negativo é publicado do mesmo jeito que resultado bom (seção 11).

Nenhum número deste eval deve ser citado sem: condição, modelo e versão, data,
n e, quando for proporção, intervalo de confiança.

## 2. Hipóteses

Hipóteses são apostas declaradas antes dos dados, não promessas. Cada uma tem
a hipótese nula correspondente; "não rejeitar a nula" é um resultado válido e
publicável.

- **H1 (correção não piora).** Com a skill, a taxa de tarefas aprovadas nos
  testes ocultos não é menor que sem a skill.
  *Nula:* a skill reduz a correção (cerimônia e regras de estilo custam
  acerto).
- **H2 (comentários na faixa humana).** Com a skill, a densidade de comentários
  não-doc por 100 LOC fica mais perto da faixa observada no baseline humano
  (seção 7) do que sem a skill — medida como **distância para a faixa**, não
  como "quanto menor, melhor" (seção 9).
  *Nula:* a distância não muda, ou muda para baixo da faixa (comentário de
  menos, inclusive onde era devido).
- **H3 (nomes menos genéricos).** Com a skill, ocorrências de nomes da lista
  fechada (seção 6.3) por 100 identificadores são menores, sem que isso venha
  acompanhado de queda de correção.
  *Nula:* a taxa não muda, ou cai só porque os nomes viraram sinônimos
  igualmente genéricos fora da lista (limitação conhecida da métrica).
- **H4 (aprovação cega).** Revisores Go, sem saber a origem, aprovam diffs com
  skill em taxa maior que diffs sem skill. **Endpoint primário** da revisão
  cega (seção 8).
  *Nula:* taxas iguais ou menores com skill.
- **H5 (detecção).** Revisores distinguem código com skill de código humano
  acima do acaso (50% no chute forçado). **Co-primário** da revisão cega —
  declarado agora, não promovido a headline depois se H4 decepcionar.
  *Nula:* detecção compatível com 50% nesta amostra (o que, sozinho, **não**
  prova indistinguibilidade; ver seção 8.4).
- **H6 (custo).** Tokens por tarefa **aprovada** com a skill não excedem os
  sem skill por margem que anule o ganho de qualidade; perguntas do grill e
  turnos são reportados junto.
  *Nula:* a skill custa mais por tarefa aprovada sem ganho correspondente em
  H1/H4.

Não há hipótese sobre "economia de X% de tokens" nem sobre equivalência a
sênior. Se um dia houver alegação de equivalência, ela exige o desenho da
seção 8.4.

## 3. Tarefas

**15 tarefas de eval**, distribuídas nas categorias abaixo. Refatoração e bug
são obrigatórias: greenfield é onde LLM mais brilha e menos se parece com
trabalho real.

| Categoria | Qtd. | O que exercita |
|---|---|---|
| Handler HTTP | 3 | contrato, status/erro, validação, `context` |
| Repositório / persistência | 3 | interface no consumidor, erro sentinela/`%w`, transação |
| Worker / concorrência | 3 | dono de goroutine, cancelamento, `go test -race` |
| Parser / CLI | 2 | entrada malformada, flags, mensagens de erro |
| Refatoração de código com cheiro | 2 | diff contido, comportamento preservado |
| Bug com teste que falha | 2 | diagnóstico, correção mínima, fast lane |

Regras das tarefas:

1. Cada tarefa tem: ID (`T01`–`T15`), enunciado fechado, repositório-base (ou
   esqueleto) idêntico entre condições, testes visíveis (os que o agente pode
   rodar) e **testes ocultos** (os que decidem correção), limite de tempo e de
   tokens por run, e critério de aprovação declarado.
2. Os enunciados finais, os repos-base e os hashes dos testes ocultos são
   commitados no congelamento do protocolo. Os testes ocultos em si podem ser
   publicados depois da rodada (para não contaminar runs futuros do mesmo
   conjunto); o hash publicado antes prova que não mudaram.
3. Escopo pequeno e revisável: o diff esperado cabe em 30–120 linhas, mesma
   granularidade dos trechos humanos do baseline e da revisão cega.
4. Sem rede, sem segredos, sem dependência de serviço externo durante o run.
   Dependências novas adicionadas pelo agente são registradas como métrica
   (seção 6.5), não proibidas em silêncio nem aceitas em silêncio.
5. **Tarefas de desenvolvimento ≠ tarefas de eval.** As tarefas usadas para
   ajustar a skill (exemplos, iteração, calibração de regra) ficam em conjunto
   separado e nunca entram no eval. A skill nunca viu as 15 tarefas de eval
   durante o desenvolvimento. Se, depois de uma rodada, a skill for ajustada
   olhando os resultados do eval, a rodada seguinte usa **tarefas novas** — as
   antigas viram conjunto de desenvolvimento e são aposentadas do eval.
   Ajustar no conjunto de teste e reportar no mesmo conjunto é overfitting com
   nome bonito.

Os enunciados concretos ainda não existem: são o próximo entregável antes do
congelamento (`PREENCHER`: link para `eval/tasks/` com as 15 tarefas).

## 4. Condições

| Condição | O que muda | Quando |
|---|---|---|
| **A — sem skill** | Prompt-base da tarefa, agente "pelado" | Fase 0 |
| **B — com skill** | Mesmo prompt-base + skill spec-vet instalada | Fase 0 |
| **C — skill + MCP** | B + servidor MCP do spec-vet | v0.2, futuro |

Regras de comparabilidade:

1. **Mesmo modelo, mesma versão, mesma época.** A e B rodam intercaladas
   (ordem aleatorizada por tarefa), não "todos os A em dezembro, todos os B em
   janeiro". Deriva de versão do modelo entre condições invalida a comparação.
2. Quando a condição C existir, **A e B são rerodadas na mesma época** que C.
   Comparar C de hoje com B de três meses atrás confunde MCP com troca de
   modelo.
3. Sessão limpa por run: sem memória de runs anteriores, sem acesso aos testes
   ocultos, sem acesso a este protocolo além do que a skill carrega.
4. Mesmo agente/harness, mesmas ferramentas, mesmos limites de tempo e tokens
   nas condições. A única diferença é a presença da skill (e, em C, do MCP).
5. Registrado por run: modelo e versão exatos, data/hora, prompt-base (hash),
   versão/commit da skill, temperatura e parâmetros relevantes, tokens de
   entrada/saída, turnos, perguntas do grill, duração, diff completo e saída
   dos testes. Run que falhou (timeout, erro, desistência) entra no dataset
   como falha — não some.

`PREENCHER` no congelamento: modelo/versão, agente/harness e versão, prompts,
limites por run.

## 5. Execuções

- **Fase 0:** 15 tarefas × 2 condições (A, B) × 3 execuções = **90 runs**.
- Três execuções por célula porque o modelo é estocástico: um run só por
  tarefa mede sorte, não comportamento.
- Nenhum run é descartado por "ficar feio". Descarte só por falha de
  infraestrutura documentada (ex.: queda do provedor no meio), com o registro
  mantido no dataset e o motivo anotado; o run substituto roda na mesma
  condição.
- Os dados brutos de todos os runs (diffs, métricas, logs) são publicados,
  inclusive os que reprovam. Um script regenera todas as tabelas a partir dos
  dados brutos.

## 6. Métricas determinísticas

Ordem importa: **correção primeiro, estilo depois.** Estilo bonito em código
que não passa no teste não é qualidade, é enfeite. Toda métrica de estilo é
reportada de dois jeitos: **incondicional** (todos os runs) e **só entre os
runs aprovados** nos testes ocultos.

Agregação: **mediana + IQR** por condição e tabela por tarefa com delta
pareado (mediana dos runs de B − mediana dos runs de A, por tarefa) e
vitória/empate/derrota por tarefa. Média com 15 tarefas é dominada por
outlier e não é headline de nada aqui.

### 6.1 Correção (gate)

- Build (`go build ./...`) passa/falha.
- `go vet ./...` limpo ou achados contados.
- Testes ocultos aprovados/total por run; **tarefa aprovada** = todos os
  testes ocultos da tarefa passam (critério por tarefa pode ser mais fino,
  desde que declarado no enunciado congelado).
- `go test -race` nas tarefas de concorrência (e onde o repo-base permitir).
- Compila de primeira: número de ciclos de correção até build verde, quando o
  harness permitir medir.

### 6.2 Comentários

Contados por AST/`go/parser` sobre os arquivos `.go` do diff (harness em
`eval/harness/`), com definições físicas exatas:

- **LOC**: linhas com código (exclui linhas em branco e linhas só de
  comentário). Linha de código com comentário no fim conta como LOC e também
  como linha de comentário inline.
- **Linhas de comentário (total)**: linhas só de comentário.
- **Doc de símbolo exportado (separado)**: subconjunto das linhas de comentário
  que formam o doc comment de símbolo exportado (função, método, tipo, var,
  const, campo exportado). Doc de exportado é obrigação idiomática em Go, não
  verbosidade — por isso é separado e a meta **não** é zero.
- **Comentário não-doc**: total − doc de exportado.
- **Inline**: linhas de código com comentário ao final.
- **Densidades por 100 LOC**: total, não-doc e inline, cada uma reportada.
  A densidade que entra em H2 é a **não-doc**.

Limitação declarada: o harness conta linhas, não julga se o comentário diz
algo útil. Comentário de "porquê" e narração do óbvio pesam igual na contagem;
quem separa os dois é a revisão cega (e, como sinal fraco, o juiz LLM da
seção 10).

### 6.3 Nomes genéricos (lista fechada)

Ocorrências, via AST, dos identificadores da lista fechada abaixo, por 100
identificadores:

```
data  result  value  item  temp  obj  info  manager  helper  util
```

Regras de contagem (implementadas no harness):

- Comparação exata, sem caixa (`Data` e `data` contam; `dataList` e
  `invoiceData` **não** contam — limitação conhecida e aceita nesta versão).
- Denominador: identificadores do AST, excluindo o nome do pacote e os
  seletores (`x.Campo` — o nome depois do ponto não foi introduzido por quem
  escreveu o trecho). Declarações e usos contam; `_` não conta.
- Idiomáticos curtos (`i`, `ctx`, `err`, `req`, `w`, `r`, receivers) não estão
  na lista e nunca contam: nome curto em escopo curto é idioma Go, não defeito.
- A lista é **fechada e publicada aqui**. Adicionar ou remover nome depois de
  ver resultado exige emenda pública e vale só para rodadas futuras.
- Reporta-se também a quebra por nome (quantos `data`, quantos `result`…),
  para a lista não virar caixa-preta.

Limitação declarada: a lista pega o genérico óbvio. `payload`, `response`,
`output` podem ser igualmente vazios no contexto e não contam. H3 pode
"melhorar" por troca de sinônimo; a revisão cega é o contrapeso.

### 6.4 Lint em dois tiers

Versão do `golangci-lint` e arquivo de configuração commitados junto com o
protocolo (`PREENCHER` no congelamento). Achados reportados **por tier**,
nunca somados num total único — total único esconde o que importa:

- **Tier bug** (provável defeito): `errcheck`, `govet`, `staticcheck`,
  `unused`, `ineffassign`.
- **Tier estilo** (convenção e legibilidade): `revive`, `errorlint`,
  `gocritic` e demais checks de estilo da config curada.

Reporta-se achados por 100 LOC em cada tier, incondicional e entre aprovados.

### 6.5 Forma do diff

- Arquivos tocados; linhas adicionadas/removidas.
- Símbolos exportados novos (superfície pública criada sem necessidade é
  cheiro).
- Dependências adicionadas ao `go.mod`.
- Complexidade ciclomática das funções novas (ferramenta e versão declaradas
  no congelamento).

Diff menor com a mesma correção é sinal forte e difícil de fingir; diff menor
com correção menor é só código faltando — por isso forma só é lida junto com
a seção 6.1.

### 6.6 Custo

- **Tokens por tarefa aprovada** (total de tokens da condição ÷ tarefas
  aprovadas), não por tarefa tentada. Se nenhuma tarefa aprovar, a métrica é
  indefinida e reporta-se o total gasto — não se inventa denominador.
- Perguntas do grill por run (e quantas mudaram a spec, quando registrável).
- Turnos e tempo de parede por run.

## 7. Baseline humano de código público

Dois usos que não se confundem: **(a)** faixa de referência das métricas
("humanos em repos bem mantidos comentam X–Y por 100 LOC"); **(b)** trechos
para a revisão cega (seção 8).

Regras:

1. **Só licenças permissivas:** MIT, BSD (2/3 cláusulas) ou Apache-2.0.
   Repositório sem licença = não usar, sem exceção. Copyleft fica fora desta
   rodada para o dataset poder ser redistribuído sem atrito.
2. **Atribuição completa** em `eval/THIRD_PARTY_NOTICES.md`: repositório, URL,
   commit SHA, caminho do arquivo/trecho, SPDX da licença, linha de copyright
   e o que foi alterado (ex.: recorte de linhas, `gofmt`). Durante a revisão
   cega a atribuição não aparece na tela (seria vazamento de condição); ela é
   publicada no manifesto quando a rodada fecha.
3. **Seleção sem viés de elite:** critérios mecânicos pré-declarados (licença
   permissiva, CI verde, commit nos últimos 12 meses, domínio parecido com o
   das tarefas), amostragem aleatória com **seed publicada**, incluindo repos
   bons-mas-comuns — não só os projetos famosos de sempre. Comparar a skill só
   contra a elite do ecossistema infla a barra; comparar só contra código
   abandonado infla a skill.
4. **Mesma granularidade:** trechos de 30–120 linhas, como os diffs gerados.
   Excluir trecho reconhecível (nome famoso, comentário que entrega o projeto)
   e registrar a exclusão.
5. **Mesmo pipeline para humano e gerado:** `gofmt`/`goimports`, mesmo
   highlight, sem nome de arquivo, sem header na tela, contexto mínimo e igual
   (spec de 2–3 linhas + código + status de testes no mesmo formato).
6. **Não renomear variáveis comuns** dos trechos humanos: nome é sinal sob
   teste. Se o humano chamou de `data`, fica `data` — e entra na faixa.

A faixa humana de cada métrica é reportada como mediana + IQR (e faixa
interquartil é a "faixa" da seção 9), com n de trechos e de repos.

## 8. Revisão cega

Fase 1, depois da Fase 0 determinística. Primeira onda: comunidade brasileira
de Go (newsletter, meetup, Slack/Discord), com textos de recrutamento escritos
à mão pelo mantenedor, título neutro ("revisão cega de código Go, 10
minutos"), sem revelar hipótese nem proporções, e convite explícito a céticos.
Recrutamento é declarado no relatório (canais, datas, n por canal), porque
amostra autosselecionada não é "devs Go em geral".

### 8.1 Formato

- Página estática com trechos e highlight + formulário sem cadastro; código
  curto liga página e resposta. Funciona no celular. Respostas nunca são
  coletadas em canal público (resposta pública contamina o próximo revisor).
  Sem e-mail obrigatório; crédito opt-in em formulário separado, não vinculado
  às respostas.
- **9 trechos por revisor, ~1 min cada, ~10 min total:** 3 humanos, 3 sem
  skill, 3 com skill. Proporções iguais para chute na classe majoritária não
  inflar acerto.
- Bloco incompleto balanceado: cada revisor vê tarefas distintas — nunca a
  mesma tarefa em duas condições. Ordem aleatória, IDs opacos. Sem feedback
  até a onda fechar; gabarito e atribuições publicados depois.

### 8.2 Perguntas por trecho

1. **"Você aprovaria este diff?"** — Aprovo / Aprovo com nits / Peço mudanças
   / Rejeito. **Endpoint primário**, dicotomizado pré-declarado aqui:
   (Aprovo + Aprovo com nits) vs. (Peço mudanças + Rejeito). A distribuição
   completa das 4 respostas é publicada junto — dicotomizar não é esconder.
2. **"Quem escreveu?"** — Humano / IA / Não sei; em seguida **"se tivesse que
   chutar?"** — Humano / IA, com confiança de 1 a 5. **Co-primário:** acurácia
   do chute forçado na comparação humano vs. com-skill (acaso = 50%). Taxa de
   "não sei" é resultado secundário, reportado como está.
3. "O que mais pesou?" (opcional): comentários / nomes / estrutura / erros e
   logs / testes / outro + linha livre.
4. "Você reconheceu este código ou o repositório?" — Sim / Não. A análise de
   sensibilidade exclui esses julgamentos.

No fim: anos de Go, frequência com que revisa PRs e relação com o projeto —
para estratificar, não para fingir representatividade.

Julgamento independente é o primário. Comparação pareada A-vs-B ("qual dos
dois você prefere?") só entra como secundário opcional, se sobrar fôlego — e
nunca substitui o primário depois do fato.

### 8.3 Tamanho de amostra, intervalos e parada

- Reporta-se sempre: nº de revisores, nº de trechos e nº de julgamentos por
  condição. Proporções levam **intervalo de Wilson de 95%**.
- Margens aproximadas (95%): n=30/condição ≈ ±18 pontos (piloto; só detecta
  efeito brutal — 60% de detecção é compatível com chute); n=100/condição ≈
  ±10 pontos (**mínimo publicável**, ~34 revisores a 3 trechos por condição);
  n=300/condição ≈ ±6 pontos (~100 revisores; separa 60% de 50% com folga,
  55% continua inconclusivo).
- Comparar aprovação entre condições custa mais caro: a margem da **diferença**
  é ≈ ±14 pontos com 100/condição. Diferença pequena com n pequeno é
  "compatível com empate e com vantagem moderada" — e é assim que se escreve.
- Julgamentos do mesmo revisor e do mesmo trecho são correlacionados:
  reporta-se também a sensibilidade agregando por revisor.
- **Regra de parada fixa:** data de fechamento ou n-alvo declarados antes de
  abrir a onda. Não se espia o resultado parcial para decidir parar quando
  ficar bonito — isso invalida os intervalos. Se a onda fechar abaixo do
  mínimo, publica-se como piloto com intervalo largo, sem maquiagem.

### 8.4 "Indistinguível" é alegação de equivalência

Não detectar diferença não é provar igualdade. A palavra "indistinguível" (e
sinônimos: "sênior não distingue", "passa por humano") só pode ser usada se:

1. a margem de equivalência for pré-declarada (ex.: detecção entre 45% e 55%);
2. o intervalo de confiança inteiro couber dentro da margem;
3. o n for da ordem de **400 julgamentos por condição** mesmo com acerto de
   exatamente 50% — é o custo de provar um "tanto faz".

Com n=100, o máximo honesto é: **"não detectamos distinção nesta amostra"**,
com o intervalo do lado. Qualquer texto do projeto (README, artigo, post)
segue esta regra; se um texto antigo violar, corrige-se o texto, não a regra.

## 9. Goodhart: distância para a faixa humana

Métrica de estilo vira alvo e o alvo apodrece: se "menos comentário" for a
meta, a skill aprende a comentar zero — inclusive onde o comentário era devido
e um humano teria escrito. Por isso:

- A métrica de comentários (e, por analogia, a de nomes e a de forma) é
  reportada como **distância para a faixa humana** (IQR do baseline, seção 7):
  dentro da faixa, distância zero; fora, distância até a borda mais próxima,
  com o sinal indicando o lado (acima = verboso demais; abaixo = calado
  demais). Os valores brutos aparecem sempre junto.
- **Correção é gate:** nenhuma melhora de estilo compensa queda em H1. Métrica
  de estilo só é comemorada entre runs aprovados.
- As métricas andam **em família**: comentários, nomes, lint, forma e custo
  são reportados juntos, inclusive as que pioraram. Melhorar uma destruindo
  outra aparece na tabela, não some dela.
- A revisão cega é o contrapeso humano: se as métricas determinísticas
  melhoram e os revisores não aprovam mais, o headline é o revisor.

## 10. Juiz LLM (sinal fraco, declarado)

Se um juiz LLM for usado, é triagem e iteração rápida — **nunca headline**.
Vieses conhecidos (posição, verbosidade, autoaperfeiçoamento; Zheng et al.,
2023) e mitigações obrigatórias:

- Juiz de família diferente da do gerador, temperatura 0, modelo e prompt
  publicados.
- Cada par julgado nas duas ordens, com **taxa de inconsistência** reportada.
- Conjunto-âncora com mutações (mesmo código com comentários inflados; com
  nomes genéricos) para medir o viés do próprio juiz.
- Concordância com humano no subconjunto que tiver revisão cega. Se juiz e
  humano divergirem, o headline é o humano e a divergência é achado a
  reportar.

## 11. Publicação de resultados, inclusive os modestos

1. Publica-se: este protocolo (antes), tarefas, dados brutos de todos os runs
   (inclusive falhas), tabelas, script que regenera tudo, atribuições do
   baseline e, na revisão cega, distribuições completas e intervalos.
2. **Resultado modesto ou negativo é publicado com o mesmo destaque** que
   resultado bom teria. A lição do ecossistema é direta: claim sem medição é
   desmontado em público; medição própria modesta e reproduzível é o
   diferencial. Esconder rodada ruim transforma o eval em peça de marketing e
   destrói exatamente a credibilidade que ele existe para construir.
3. Linguagem de compatibilidade, não de prova: "compatível com empate e com
   vantagem moderada", "não detectamos distinção nesta amostra". Nada de
   "provamos", "sênior não distingue" ou percentual sem intervalo e sem n.
4. Template de comunicação (repo e blog):

   > Em 15 tarefas Go (protocolo e dados brutos em `eval/`), a mediana de
   > comentários não-doc por 100 LOC foi X sem skill, Y com spec-vet, contra
   > faixa humana de A–B em repos permissivos comparáveis. Na revisão cega, N
   > revisores deram M julgamentos por condição: aprovação de P% (IC95 a–b)
   > com skill vs. Q% (c–d) sem; detecção humano-vs-skill de R% (e–f), contra
   > 50% do chute. Isso é compatível com [empate / vantagem moderada /
   > distinção clara] e **não** prova indistinguibilidade de um sênior.
   > Limitações: revisores autosselecionados via [canais], tarefas de escopo
   > pequeno, um único modelo/versão.

5. O resultado é devolvido ao canal que recrutou os revisores (newsletter,
   meetup, comunidade), com agradecimento e crédito opt-in de quem autorizou.

## 12. Emendas e desvios

- Emenda a este protocolo é pública, datada, com motivo, e vale para rodadas
  futuras. Emenda depois de ver resultado não reescreve a rodada que já rodou.
- Desvio durante uma rodada (falha de infra, tarefa quebrada, vazamento de
  condição) é registrado em log de desvios publicado junto com os dados, com o
  impacto estimado. Desvio escondido é pior que desvio.
- Checklist de congelamento da Fase 0: [ ] 15 tarefas commitadas com hashes
  dos testes ocultos · [ ] prompts commitados · [ ] modelo/agente/limites
  preenchidos · [ ] versão e config de lint commitadas · [ ] critérios e seed
  do baseline declarados · [ ] este documento sem `PREENCHER`.

## 13. Limitações conhecidas deste desenho

- 15 tarefas pequenas não representam um codebase real nem trabalho de semanas;
  representam diffs revisáveis, que é onde a alegação da skill mora.
- Um único modelo/versão por rodada: resultado não generaliza para "LLMs" nem
  para o próximo modelo. Rodada nova, número novo.
- Revisores autosselecionados da comunidade BR primeiro: estratificação ajuda,
  representatividade não se finge.
- Métricas determinísticas contam forma, não intenção (seções 6.2 e 6.3). É
  por isso que correção é gate e revisão cega é endpoint primário — e não o
  contrário.
