# Referência Go — logs proporcionais

Cards curtos, lidos sob demanda. Log é para quem opera o sistema às 3h da
manhã: cada linha precisa merecer existir, e nenhuma pode vazar o que não
deve.

## GO-LOG-01 — Log estruturado com `log/slog`, campo com chave estável

**Regra:** `slog.Info("invoice charged", "invoice_id", id, "amount_cents",
cents)` — mensagem curta e estável, dado variável em campo, nunca
interpolado na mensagem. Chave de campo é contrato: mesmo nome em todo o
serviço (`invoice_id`, não ora `id`, ora `invoiceId`).
**Porquê:** mensagem interpolada não agrega nem filtra; campo estruturado
permite buscar "todas as falhas desta fatura" sem regex sobre texto livre.

**Fonte:** [Go blog — Structured Logging with slog](https://go.dev/blog/slog); [pkg.go.dev/log/slog](https://pkg.go.dev/log/slog).

## GO-LOG-02 — Erro se loga uma vez, na borda; log não substitui retorno

**Regra:** camada interna retorna erro (GO-ERR-01); handler/job loga uma vez
com o contexto da operação. Logar e seguir como se nada fosse, engolindo o
erro, é proibido fora de decisão explícita e comentada.
**Porquê:** log duplicado em cada camada infla volume e esconde o sinal;
erro engolido com log é falha silenciosa com testemunha.

**Fonte:** [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md), § Handle Errors Once.

## GO-LOG-03 — Nível proporcional à ação de quem lê

**Regra:** `Error` = alguém precisa agir ou o usuário foi afetado; `Warn` =
degradação recuperável que merece atenção agregada; `Info` = marco de ciclo
de vida (subiu, job terminou, migração aplicada); `Debug` = diagnóstico de
desenvolvimento. Sem `Info` por item em loop/hot path.
**Porquê:** nível inflado treina plantão a ignorar `Error`; volume por item
custa dinheiro e enterra o marco importante no meio do ruído.

**Fonte:** [pkg.go.dev/log/slog](https://pkg.go.dev/log/slog), § Levels; política do spec-vet.

## GO-LOG-04 — Sem segredo, sem PII, sem payload inteiro

**Regra:** nunca logue token, senha, número de cartão, documento pessoal nem
corpo inteiro de request/response. Logue identificador e metadado
(`invoice_id`, tamanho, status); o dado sensível mora no sistema dele, com
controle de acesso.
**Porquê:** log é copiado, retido e lido por mais gente que o banco de dados;
vazamento por log é o caminho mais comum e menos auditado.

**Fonte:** política do spec-vet; [Google Go Style Guide — Best Practices](https://google.github.io/styleguide/go/best-practices.html), § Logging (quando o projeto tiver guia próprio, ele vence este card).
