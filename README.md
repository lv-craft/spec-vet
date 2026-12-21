# spec-vet

Uma skill para agentes de código que entrevista antes de programar, escreve uma
spec mínima revisável e só então gera código Go — com nomes de domínio,
comentários proporcionais e um eval público para medir se isso ajuda de verdade.

> **Status: v0.2.0.** Dois defeitos apontados pelo
> mantenedor usando a v0.1.0 — comentário demais mesmo com a skill, e código
> gerado em português por imitação das instruções — viraram regra dura:
> identificadores/comentários em inglês por padrão (português só na borda ou
> onde o repo já usa) e orçamento de comentários contável (godoc 1–2 linhas,
> orçamento total medido por script (godoc dentro: 2 + 2/arquivo + 8%), sem lista de justificativa). O protocolo do eval já
> está neste repositório, mas nenhum resultado foi medido ou publicado até aqui.
> Qualquer número que apareça neste projeto no futuro virá acompanhado dos dados
> brutos e do método que o gerou.

## O problema

Código gerado por IA costuma compilar e passar nos testes, mas chega na revisão
com três vícios recorrentes:

1. **Verbosidade** — comentários que narram o óbvio linha a linha
   (`// incrementa o contador` acima de `contador++`), helpers desnecessários e
   abstrações que ninguém pediu.
2. **Nomes genéricos** — `data`, `result`, `info`, `manager`, `helper`,
   `processor`: nomes que continuariam "certos" em qualquer outro programa e
   por isso não dizem nada sobre este.
3. **Falta de padronização** — cada tarefa sai num estilo, sem contrato claro
   do que foi decidido, do que ficou fora de escopo e de como o comportamento
   será verificado.

E há um quarto problema, anterior ao código: o agente começa a programar antes
de as decisões caras de reverter estarem claras — assinatura pública, semântica
de erro, cancelamento, idempotência. Corrigir isso depois custa um retrabalho
inteiro; perguntar antes custa algumas linhas.

## A hipótese (declarada, não medida)

A meta do spec-vet é que o diff produzido com a skill seja difícil de
distinguir, numa revisão cega, do diff de um desenvolvedor Go experiente — e,
mais importante, que seja aprovado sem pedidos de mudança com frequência
comparável.

Isso é uma **hipótese e uma meta**, não um resultado. Ela será testada pelo
[eval público](eval/PROTOCOL.md): revisão cega de diffs com e sem a skill,
mais métricas determinísticas (nomes genéricos detectáveis, densidade de
comentários de narração, achados de lint, compila de primeira, testes da
tarefa, perguntas feitas e quantas mudaram a spec). Enquanto o eval não rodar,
este README não promete economia de tokens, ganho de qualidade nem
"indistinguível de sênior" — promete só o processo abaixo e a medição aberta,
mesmo se o resultado for modesto.

## Como funciona

```
pedido
  → 0. Triagem     o porte da tarefa decide a cerimônia
  → 1. Inspeção    fatos vêm do repositório, nunca de pergunta ao usuário
  → 2. Grill       entrevista curta, só decisões caras de reverter
  → 3. Spec mínima contrato de uma página, revisável antes do código
  → 4. Código      regras de nomes, comentários e idioma Go
  → 5. Check       lint + testes da spec; no máximo 2 ciclos de correção
  → 6. Entrega     diff + decisões tomadas + evidência dos testes
```

**Triagem e fast lane.** Bugfix com reprodução em teste, refactor sem mudança
de comportamento, mudança interna reversível ou spike descartável pulam grill e
spec: zero perguntas, e o contrato é o teste que falha antes e passa depois. A
skill diz em voz alta que pulou e por quê, em vez de gerar cerimônia.

**Grill com teto.** Para tarefa normal, no máximo **5 perguntas no total**,
cada uma com uma recomendação anexada (`Q1. … → recomendo: …`), para um "sim"
aceitar. Só entra pergunta cuja resposta é cara de reverter ou muda contrato:
assinatura pública, semântica de erro, `context`/timeout, dono de goroutine,
interface no consumidor vs. tipo concreto, idempotência. Fato que o repositório
responde não vira pergunta. Atingido o teto, a skill registra as premissas
assumidas e prossegue — o teto nunca bloqueia a tarefa.

**Spec mínima.** Um arquivo, teto de uma página: assinaturas Go das APIs
novas ou alteradas, semântica de erro, concorrência e ciclo de vida,
invariantes e limites, fora de escopo explícito e **aceitação como nomes de
testes** (`TestX_QuandoY_RetornaZ`). A spec é andaime revisável antes do
código, não fonte da verdade eterna: quem guarda o contrato depois é o teste,
que falha no CI em vez de apodrecer em silêncio.

**Código.** Duas frentes de regra, além do idioma Go:

- *Nomes respondem "o quê do domínio", não "que tipo de coisa é"*:
  `taxableTotalCents`, não `result`; `pendingOrders`, não `data`. Escopo curto
  tolera nome curto (`i`, `err`, `ctx`); escopo longo exige nome completo.
- *Comentário explica contrato e porquê, nunca narra o código*: doc comment em
  API exportada dizendo o que ela garante e como falha; comentário interno só
  quando a razão da escolha não está visível no código.

O que é mecânico (initialisms, stuttering, nome curto demais para o escopo,
identificadores banidos do projeto) fica para o linter; o que é julgamento —
nenhum linter sabe que `result` deveria ser `invoiceTotal` — a skill revisa no
diff contra o domínio e lista as renomeações na entrega.

## Exemplos

Três antes/depois curtos, com código Go que compila, mais o fluxo
inteiro executado numa tarefa pequena:

1. [Nomenclatura genérica → nomes de domínio](examples/01-nomenclatura.md)
2. [Comentários de narração → contrato e porquê](examples/02-comentarios.md)
3. [Grill capado + spec mínima de uma tarefa pequena](examples/03-grill-e-spec.md)
4. [Smoke test de ponta a ponta: desconto progressivo, com saídas reais](examples/04-smoke-test/README.md)

## Instalação

O spec-vet segue o formato aberto **Agent Skills**: uma pasta com um
`SKILL.md` (descrição curta sempre visível ao agente; o corpo só é carregado
quando a skill é acionada) e arquivos de referência lidos sob demanda. Não
há registry próprio nem servidor: a unidade de distribuição é este
repositório, e os comandos abaixo instalam a partir dele.

> **Nota de confiança, antes de qualquer canal:** uma skill é instrução que
> roda com as permissões do seu agente e do seu usuário. Leia o `SKILL.md`
> antes de instalar — de qualquer projeto, inclusive este. O spec-vet é só
> Markdown: sem scripts, sem rede, sem segredos, sem `allowed-tools`. Confira
> você mesmo: são menos de 200 linhas de corpo mais os cards em
> `skills/spec-vet/references/`.

### 1. `npx skills` (skills.sh)

Requer Node ≥ 22.20:

```sh
npx skills add lv-craft/spec-vet --skill spec-vet -a claude-code
```

`-a` escolhe o agente de destino. A listagem no skills.sh nasce da
telemetria de instalação da CLI; para instalar sem enviar telemetria, rode
com `DISABLE_TELEMETRY=1` (a CLI também respeita `DO_NOT_TRACK=1`).

### 2. `gh skill` (GitHub CLI)

Requer `gh` ≥ 2.90; o comando está em **public preview** e pode mudar.
Leia antes de instalar, com o preview:

```sh
gh skill preview lv-craft/spec-vet spec-vet
gh skill install lv-craft/spec-vet spec-vet --agent claude-code --scope project
```

`--agent` escolhe o agente, `--scope project|user` decide entre o projeto e
o seu usuário, e `--pin <tag-ou-commit>` fixa uma versão (ex.:
`--pin v0.2.0`) em vez de seguir a branch padrão.

### 3. Plugin do Claude Code

Este repositório é plugin e marketplace ao mesmo tempo
(`.claude-plugin/plugin.json` + `.claude-plugin/marketplace.json`):

```sh
claude plugin marketplace add lv-craft/spec-vet
claude plugin install spec-vet@spec-vet
```

Instalado como plugin, a skill é invocável como `/spec-vet:spec-vet`
(namespace do plugin), além do acionamento automático pela descrição.

### 4. Manual, sem ferramenta nenhuma

Copie a pasta `skills/spec-vet/` inteira (o `SKILL.md` **e** a pasta
`references/` dentro dela) para o diretório de skills do seu agente:

| Agente | Destino no projeto |
|---|---|
| Claude Code | `.claude/skills/spec-vet/` |
| Codex | `.agents/skills/spec-vet/` |
| Cursor | `.cursor/skills/spec-vet/` |
| Gemini CLI | `.gemini/skills/spec-vet/` |
| GitHub Copilot | `.github/skills/spec-vet/` |

Instalação global (ex.: `~/.claude/skills/`) vale só na sua máquina: não
sobe para sessões cloud/remotas nem para o resto do time. Para a skill valer
em todo lugar onde o projeto roda, commite a pasta no projeto. Invocação
manual: `/spec-vet` na maioria dos agentes, `$spec-vet` no Codex — ou deixe
o acionamento automático pela descrição fazer o trabalho.

## O que tem na v0.1 — e o que não tem

**Tem:**

- A skill Go completa (`skills/spec-vet/`): triagem/fast lane, grill com
  teto de 5, spec mínima, regras de nomes e comentários, check e entrega
  com evidência — com 34 cards de referência Go dentro da própria pasta da
  skill, para a instalação levar tudo junto.
- Um [`.golangci.yml`](.golangci.yml) curado (golangci-lint v2): lista
  fechada de linters, cada escolha e cada exclusão comentadas. A skill
  oferece a config; nunca a impõe.
- Os exemplos acima, incluindo o smoke test executado com saídas reais.
- O [protocolo do eval público](eval/PROTOCOL.md), para a medição nascer
  aberta e reproduzível.

**Não tem:**

- **MCP.** Um servidor MCP local só entra numa v0.2 se o eval mostrar que ele
  melhora algum número medido. Sem medição, sem servidor.
- **Java.** Go é a primeira linguagem; Java é a segunda planejada, reusando o
  núcleo agnóstico em [`core/`](core/) (grill, spec, nomes, comentários,
  entrega). A estrutura está reservada em `skills/spec-vet-java/`, ainda sem
  `SKILL.md` — ou seja, ainda não é uma skill instalável.
- **Resultados.** Nenhum número de qualidade ou de tokens foi medido ainda.
  Quem afirmar o contrário em nome deste projeto está inventando.

## Eval público

O protocolo — tarefas, condições com/sem skill, revisão cega, métricas e
formato dos dados brutos — está em [eval/PROTOCOL.md](eval/PROTOCOL.md).
Resultados, quando existirem, serão publicados com os dados brutos versionados
neste repositório, inclusive se forem desfavoráveis. Para propor uma tarefa de
eval ou uma regra nova, veja [CONTRIBUTING.md](CONTRIBUTING.md).

## Feedback

Usou a spec-vet num projeto real? O relato — bom ou ruim — é o que decide
o que entra na próxima versão:

- [Relato de uso](https://github.com/lv-craft/spec-vet/issues/new?template=relato-de-uso.yml):
  contexto, o que ajudou, o que atrapalhou.
- [Bug da skill](https://github.com/lv-craft/spec-vet/issues/new?template=bug.yml)
  e [sugestão de regra](https://github.com/lv-craft/spec-vet/issues/new?template=regra.yml)
  (regra sem fonte não entra — veja o [CONTRIBUTING](CONTRIBUTING.md)).
- Pergunta ou ideia solta: [Discussões](https://github.com/lv-craft/spec-vet/discussions).

## Créditos e fontes

- A ideia da entrevista de decisões (grilling) é inspirada no trabalho de
  [Matt Pocock](https://github.com/mattpocock/skills) (`grill-me` /
  `grill-with-docs`). A implementação aqui é reescrita com texto próprio e
  adaptada — teto de perguntas, fast lane e saída direto para a spec — mas a
  inspiração é dele e fica creditada.
- As regras de Go destilam fontes públicas consagradas:
  [Effective Go](https://go.dev/doc/effective_go),
  [Google Go Style Guide](https://google.github.io/styleguide/go/) e
  [Uber Go Style Guide](https://github.com/uber-go/guide). Regra sem fonte não
  entra (veja o CONTRIBUTING).

## Licença

[MIT](LICENSE) © 2026 Bruno Mendes.
