# Avisos de terceiros — baseline humano do eval

Este arquivo atribui todo código de terceiros usado no eval do spec-vet:
trechos do baseline humano (faixa de referência das métricas e material da
revisão cega, PROTOCOL.md §7–§8). Nenhum trecho entra no dataset sem uma
entrada completa aqui.

**Estado atual:** nenhuma entrada. Nenhum código de terceiro foi incluído
ainda; este arquivo é o formato que as entradas vão seguir.

## Regras

1. Só licenças permissivas: **MIT**, **BSD-2-Clause**, **BSD-3-Clause** ou
   **Apache-2.0** (identificador SPDX). Repositório sem licença não é usado.
2. Cada trecho tem entrada própria, mesmo que vários venham do mesmo repo.
3. A entrada registra o commit exato (SHA completo) de onde o trecho saiu —
   "branch main" não é atribuição, é alvo móvel.
4. Alterações são declaradas: recorte de linhas, `gofmt`/`goimports`,
   remoção de header. Variáveis comuns **não** são renomeadas (nome é sinal
   sob teste); se algum dia forem, isso entra em "alterações" e invalida o
   trecho para a métrica de nomes.
5. Durante uma onda de revisão cega, este arquivo não é mostrado aos
   revisores (atribuição vazaria a condição); ele é publicado quando a onda
   fecha, junto com o gabarito.
6. O texto integral da licença de cada repo usado fica reproduzido ou
   linkado de forma estável na entrada, conforme a licença exigir
   (MIT/BSD: manter copyright e permissão; Apache-2.0: manter NOTICE quando
   existir e marcar arquivos alterados).

## Formato da entrada

```markdown
### <id-do-trecho> — <repo>

- **Repositório:** <owner/nome> (<URL>)
- **Commit:** <SHA completo>
- **Arquivo:** <caminho/no/repo.go>, linhas <início>–<fim>
- **Licença (SPDX):** <MIT | BSD-2-Clause | BSD-3-Clause | Apache-2.0>
- **Copyright:** <linha de copyright como consta no repo>
- **Uso no eval:** <faixa de referência | revisão cega onda N | ambos>
- **Alterações:** <nenhuma | recorte de linhas X–Y | gofmt | ...>
- **Texto da licença:** <link estável ou reprodução integral abaixo>
```

## Entradas

<!-- Nenhuma ainda. A primeira entrada só aparece junto com o primeiro
     trecho do baseline, selecionado pelos critérios mecânicos e pela seed
     declarados no congelamento do PROTOCOL.md. -->
