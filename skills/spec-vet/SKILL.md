---
name: spec-vet
description: "Escreve, corrige e revisa código Go com entrevista curta de decisões (grill com teto de 5 perguntas; 0 em tarefa pequena), spec mínima de uma página com aceitação como nomes de testes, nomes de domínio anti-genéricos em inglês, orçamento de comentários verificável e check mecânico (go vet, testes, golangci-lint). Use ao implementar, corrigir ou refatorar código Go, criar feature, endpoint ou handler, quando pedirem spec, grill, entrevista ou SDD antes de programar, review de diff, ou melhorar a qualidade de código gerado por IA — mesmo sem citar esta skill. Writes and reviews Go code with a capped decision interview and a one-page spec. Não use para outras linguagens."
license: MIT
compatibility: "Requer Go 1.22+ para compilar e testar; golangci-lint v2 é opcional e só alimenta o check mecânico (sem ele, o fluxo degrada para go vet + testes)."
metadata:
  version: "0.1.1"
  project: "spec-vet"
---

# spec-vet — Go

Entreviste pouco, especifique numa página, escreva Go idiomático com nomes de
domínio em inglês e poucos comentários justificáveis, prove com teste e lint. A meta é diff que
um sênior aprovaria sem pedir mudança — sem cerimônia que custe mais que o
retrabalho que ela evita.

**Precedência quando houver conflito:** convenção do repositório > padrão do
time > esta skill > Uber/Google Go Style Guide > Effective Go > Clean Code
(adaptado ao idioma Go, nunca literal — getter/setter e classe utilitária não
são Go). Regra desta skill que contradiz o repositório perde, e a divergência
é declarada na entrega, não aplicada em silêncio.

## Fluxo

### 0. Triagem — o porte decide a cerimônia

- **Fast lane (0 perguntas, sem spec):** bugfix com reprodução em teste,
  refactor sem mudança de comportamento, mudança interna reversível, spike
  descartável, diff revisável de uma sentada. Declare em voz alta:
  "pulando grill e spec: <motivo>". O contrato é o teste que falha antes e
  passa depois.
- **Normal:** grill capado (≤5 perguntas) + spec mínima.
- **Arquitetural/API pública:** grill estendido (9–12) só se o usuário pedir
  "grilling completo". Relentless nunca é padrão.

### 1. Inspect — fatos vêm do repositório, nunca de pergunta

Antes de perguntar ou escrever, levante em uma passada curta: versão do Go
(`go.mod`), layout e fronteiras de pacote, idioma vigente dos identificadores/
comentários, convenções vigentes de erro/log/teste, `.golangci.yml` existente, `GLOSSARY.md`, artefato de SDD já usado
(Spec Kit/OpenSpec/Kiro) e o código vizinho ao ponto de mudança. Fato que o
repositório responde não vira pergunta nem premissa.

### 2. Grill capado — só decisão cara de reverter

Resumo operacional (autossuficiente; o núcleo agnóstico do repositório
spec-vet aprofunda, mas não é pré-requisito):

- Teto: **≤5 perguntas no total, ≤2 rodadas** (0 na fast lane).
- Só pergunta o que muda contrato ou é caro de reverter: assinatura pública/
  compatibilidade, semântica de erro (sentinel vs. tipo, wrap ou não),
  `context`/cancelamento/timeout, dono de goroutine/canal, interface no
  consumidor vs. tipo concreto, generics vs. interface, persistência/
  transação/idempotência, hot path com orçamento de alocação. O resto é
  default idiomático silencioso.
- Formato de uma linha, recomendação anexada: `Q1. <pergunta> → recomendo:
  <default idiomático>`. "Sim" aceita; "decide você" é resposta válida.
- Usuário aceitou 3 recomendações seguidas sem discutir? Encurte: assuma os
  defaults restantes. Teto atingido não bloqueia: registre ≤3 premissas e
  prossiga.
- Dúvida de performance se resolve com benchmark; de forma de API, com esboço
  de assinatura compilável. Não entreviste o que se mede ou se prototipa.
- Saída do grill é decisão na spec — nunca transcrição da conversa.

### 3. Spec mínima — ≤1 página, aceitação executável

Conteúdo: contrato público
(assinaturas Go), semântica de erro, concorrência/ciclo de vida, invariantes
e limites, **fora de escopo explícito** e **aceitação como nomes de testes**
(`TestCharge_WhenCardDeclined_ReturnsErrCardDeclined`). Se o projeto já
usa Spec Kit/OpenSpec/Kiro, escreva no artefato dele; não crie arquivo
concorrente. Mostre a spec ao usuário antes do código quando houver decisão
de contrato; em tarefa normal sem decisão nova, siga e anexe à entrega.

### 4. Código — invariantes Go

- **Erros:** trate uma vez (log **ou** return); wrap com `%w` + contexto que
  acrescenta dado; sentinel para identidade, tipo para dados, comparação via
  `errors.Is/As`; mensagem minúscula sem pontuação; sem `panic` em lib.
  (`references/errors.md`)
- **Contexto e concorrência:** `ctx` primeiro parâmetro, nunca em struct,
  nunca `Background()` no meio da pilha; toda goroutine tem dono e saída;
  quem escreve no canal fecha; timeout mora na borda. (`references/concurrency.md`)
- **Interfaces:** pequena e no consumidor; aceite interface, retorne concreto;
  nada de interface prematura com uma implementação só. (`references/interfaces.md`)
- **Tipos e valores:** zero value útil quando possível; ponteiro só para
  mutação, identidade ou struct grande; `nil` vs. vazio é decisão consciente
  (slice `nil` serializa `null`, vazio serializa `[]`); generics só quando o
  parâmetro de tipo é real, não para imitar template de outra linguagem.
- **Pacotes:** nome curto de domínio; `util`/`common`/`helpers` proibidos;
  dependência aponta para dentro (domínio não importa infraestrutura) quando
  o repositório já segue essa fronteira — não imponha arquitetura que o
  projeto não tem.

**Idioma do código — regra dura, sem exceção silenciosa:** identificadores,
nomes de pacote e de arquivo, nomes de teste/subteste, comentários e godoc
são escritos **em inglês por padrão**; repositório novo nasce em inglês. O
idioma da conversa com o usuário e o idioma desta skill **não** são o idioma
do código — não imite o português das instruções. Português só entra onde o
repositório já o usa de forma consistente (convenção vigente vence, declarada
na entrega) ou na borda voltada ao usuário final: texto de UI, mensagem de
bot, contrato de API já publicado, schema já aplicado. Misturar idiomas no
mesmo pacote é defeito, não estilo.

**Nomes anti-genéricos** (`references/naming.md`): proibido por padrão
`data`, `info`, `result`, `temp`, `value`, `item`, `obj`, `manager`,
`helper`, `utils`, `processor`, `handler`/`service` sem domínio — quando há
nome de domínio disponível. Nome responde "o quê do domínio"
(`pendingOrders`, não `data`). Teste de bolso: se o nome continuaria certo em
qualquer outro programa, está genérico demais. Escopo curto tolera nome curto
(`i`, `err`, `ctx`); escopo longo exige nome completo. Initialisms em caixa
alta (`userID`, `parseURL`), sem stuttering (`user.Name`), receiver de 1–2
letras consistente, sentinel `ErrX`, termo do glossário é o nome no código.

**Comentários: 3 camadas com orçamento verificável**
(`references/comments.md`): (1) godoc obrigatório em símbolo exportado,
começando pelo nome, **1–2 linhas** de contrato e como falha — mais que isso
só com garantia de concorrência/ownership que não caiba; (2) interno só
porquê não óbvio — razão da escolha, restrição externa, invariante, surpresa
deliberada; (3) proibido narração de linha **e de bloco** (`// valida o
input` acima do bloco de validação é narração), repetição de nome/tipo,
cabeçalho decorativo, código comentado, TODO sem dono/contexto. **Teto:**
linhas de comentário interno novas < 10% das linhas de código novas do diff
(godoc fora da conta); estourar exige justificativa declarada na entrega.
Antes de entregar, liste cada comentário adicionado com uma linha de
justificativa — o que não se justifica em uma linha, apaga. Metade da
limpeza de comentário é renomear: nome de domínio dispensa narração.

**Logs proporcionais** (`references/logging.md`): `log/slog` estruturado,
chave de campo estável, mensagem curta sem interpolar dado; erro logado uma
vez na borda; nível proporcional à ação de quem lê (sem `Info` por item em
loop); nunca segredo, PII ou payload inteiro.

### 5. Check mecânico — máximo 2 ciclos

1. `gofmt`/`goimports`, `go vet ./...`, testes da aceitação (`go test ./...`
   ou o subconjunto afetado, declarando qual).
2. Se houver `golangci-lint` e config no repositório, rode a config do
   repositório. Se não houver config, ofereça a curada do spec-vet
   (`.golangci.yml` curado na raiz do repositório spec-vet, se acessível)
   — não a imponha nem a copie sem o usuário aceitar.
3. Corrija achados de verdade; `//nolint` só com linter nomeado e motivo
   escrito, nunca em massa para calar a ferramenta.
4. **Revisão de julgamento sobre o diff** (o que linter nenhum pega): nomes
   novos contra o domínio/glossário e o idioma (inglês, salvo convenção do
   repo declarada), comentários novos contra as 3 camadas e o teto de 10%,
   cada teste de aceitação da spec existe e passa. Liste renomeações feitas.
5. Dois ciclos de correção no máximo. Se o segundo não fechar, pare e reporte
   o que resta com a saída — não entre em loop de lint nem reescreva o que já
   estava aprovado.

### 6. Entrega com evidência

Entregue: resumo do diff, decisões do grill e premissas assumidas, a lista
de comentários adicionados com uma linha de justificativa cada (ou "nenhum
comentário interno adicionado"), fora de
escopo, testes rodados com resultado (comando + saída resumida), resultado do
lint ou a declaração de que ele não rodou e por quê, e qualquer divergência
entre esta skill e a convenção do repositório. `GLOSSARY.md` só se um termo de domínio
recorrente e ambíguo tiver sido resolvido na conversa; ADR só se a decisão
for difícil de reverter, surpreendente sem contexto e resultado de trade-off
real — artefato sem leitor é custo.
Nunca afirme "testes passam" sem ter rodado; nunca esconda ciclo de check que
falhou.

## References sob demanda

Leia só o arquivo do tema que a tarefa toca; o corpo acima basta para tarefa
comum. Caminhos relativos à pasta desta skill:

| Arquivo | Leia quando |
|---|---|
| `references/errors.md` | a tarefa cria/alterar tratamento de erro, sentinel, wrap ou API que falha |
| `references/concurrency.md` | há goroutine, canal, `context`, timeout ou cancelamento |
| `references/naming.md` | há símbolo novo/renomeado, pacote novo ou termo de domínio em disputa |
| `references/comments.md` | há símbolo exportado novo ou comentário/godoc em revisão |
| `references/interfaces.md` | há interface nova, mock/fake ou fronteira entre pacotes |
| `references/tests.md` | vai escrever/alterar teste além dos nomes de aceitação da spec |
| `references/logging.md` | a tarefa adiciona/altera log ou observabilidade |

Se um arquivo de referência não estiver presente (instalação parcial), siga
só este corpo — ele é autossuficiente; references são profundidade, não
pré-requisito.

## Anti-padrões desta skill

- Perguntar fato que o repositório responde; entrevistar além do teto;
  transformar fast lane em cerimônia.
- Spec que descreve implementação, repete documentação existente ou não tem
  fora de escopo.
- Gerar helper/abstração que ninguém pediu, interface para uma implementação
  só, comentário que narra linha ou bloco, nome que caberia em qualquer
  programa, identificador/comentário em português porque a conversa ou esta
  skill estão em português.
- Calar linter com `//nolint` genérico, rodar check em loop, entregar sem
  evidência ou com evidência inventada.
- Gastar token relendo artefato: a spec mínima é o único documento que
  acompanha a implementação.
