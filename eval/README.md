# eval do spec-vet

Medição pública da skill: o código com spec-vet fica mais perto do código
humano — e é aprovado por revisores que não sabem a origem — ou não fica?
Método, hipóteses e regras de publicação estão no
[PROTOCOL.md](PROTOCOL.md), pré-registrado antes da primeira execução que
conte para resultado. Resultado modesto é publicado do mesmo jeito que
resultado bom.

## Como rodar o harness de métricas

Requer Go (testado com go1.25.5; o módulo declara `go 1.23`). Só stdlib,
nenhuma dependência externa.

```sh
cd eval/harness
go run . example            # texto legível, por arquivo + agregado
go run . -json example      # JSON (mesmos campos, snake_case)
go run . -include-tests .   # inclui _test.go (padrão: exclui)
go test ./...               # testes do próprio harness
```

O alvo pode ser um diretório (recursivo; pula `vendor/` e diretórios
ocultos) ou um arquivo `.go` único. Código de saída: `0` ok, `1` houve erro
de parse em algum arquivo (o relatório sai mesmo assim), `2` erro de uso.

O harness mede, por arquivo e no agregado (definições exatas no
PROTOCOL.md §6.2–6.3):

- LOC (linhas com código), linhas em branco e total;
- comentários: total de linhas só-comentário, doc de símbolo exportado
  separado, não-doc (total − doc) e inline; densidades por 100 LOC;
- nomes genéricos da lista fechada (`data result value item temp obj info
  manager helper util`) por 100 identificadores, via AST, com quebra por
  nome;
- símbolos exportados de topo.

Em `harness/example/` há dois arquivos contrastantes que fazem a mesma
conta de fatura: `verbose.go` (estilo IA verboso, nomes genéricos) e
`clean.go` (limpo). A saída real do harness sobre eles está capturada em
`harness/EXAMPLE_OUTPUT.md`.

## O que já existe

- `PROTOCOL.md` — pré-registro: hipóteses, 15 tarefas por categoria,
  condições (sem skill / com skill; skill+MCP na v0.2), 3 execuções por
  célula (90 runs na Fase 0), métricas determinísticas, baseline humano,
  revisão cega (endpoint primário aprovação, co-primário detecção, Wilson,
  parada fixa, equivalência), Goodhart e regra de publicação.
- `harness/` — esqueleto executável das métricas de comentários e nomes,
  com testes e exemplo contrastante rodado.
- `THIRD_PARTY_NOTICES.md` — formato de atribuição do baseline humano
  (ainda sem entradas: nenhum código de terceiro foi incluído).

## O que falta

- **Tarefas:** escrever as 15 tarefas de eval (enunciado, repo-base, testes
  visíveis e ocultos) e o conjunto separado de tarefas de desenvolvimento.
  Sem isso o protocolo não congela (campos `PREENCHER`).
- **Runs:** rodar a Fase 0 (15 × 2 condições × 3 execuções), publicar dados
  brutos inclusive falhas, e o script que regenera as tabelas. Correção
  (build/vet/testes ocultos/`-race`), lint em dois tiers, forma do diff e
  tokens por tarefa aprovada ainda não estão no harness — hoje ele cobre só
  comentários, nomes e símbolos exportados.
- **Baseline humano:** selecionar trechos de repos MIT/BSD/Apache-2.0 pelos
  critérios mecânicos do protocolo, com seed publicada, e preencher o
  `THIRD_PARTY_NOTICES.md`.
- **Revisão cega:** página de trechos + formulário sem cadastro, onda 1 na
  comunidade BR de Go, mínimo publicável de ~100 julgamentos por condição
  (~34 revisores). "Indistinguível" só com equivalência demonstrada
  (PROTOCOL.md §8.4) — até lá, a frase honesta é "não detectamos distinção
  nesta amostra", com intervalo.
