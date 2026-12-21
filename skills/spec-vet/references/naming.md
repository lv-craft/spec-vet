# Referência Go — nomenclatura (menor nome que desambigua)

Leia quando há termo de domínio em disputa ou pacote novo. Nome dispensa
comentário — mas nome longo repetindo contexto é outra assinatura de IA.

## GO-NAME-01 — Domínio quando o escopo pede; curto quando o contexto já diz

**Regra:** proibido por padrão em escopo longo, quando há nome de domínio:
`data`, `info`, `result`, `temp`, `value`, `item`, `obj`, `manager`,
`helper`, `utils`, `processor`, `handler`/`service` sem domínio. Mas o
contexto conta como nome: dentro de `Invoice`, `total` basta;
`invoiceTotalCents` só se o escopo mistura totais ou moedas. Escopo de
poucas linhas tolera `i`, `err`, `ctx`, `total`. Teste de bolso revisado:
**se o nome precisa de comentário para ser entendido, está genérico; se
repete pacote/tipo/receiver, está longo.**
**Porquê:** a regra antiga (banir genérico + escopo longo exige nome
completo) produzia nome-composto que repete o contexto e colide com o
anti-stuttering — verbosidade migrando do comentário para o identificador.

## GO-NAME-02 — Sem stuttering, inclusive o do hexagonal

**Regra:** `user.Name`, não `user.UserName`; `invoice.Total`. Se a
arquitetura produz `config.Config` ou `application.HealthService`, renomeie
pacote ou tipo (`config.Load`, `health.Service`) em vez de aceitar o eco.
Pacote: nome curto de domínio; `util`/`common`/`helpers`/`misc` proibidos.
Receiver 1–2 letras consistente. Initialisms em caixa alta (`userID`,
`parseURL`, `httpClient`). Sentinel `ErrX`, tipo de erro `XError`, booleano
afirmativo (`enabled`, não `notDisabled`).

## GO-NAME-03 — Glossário mapeia, código fala o idioma do repo

**Regra:** termo canônico **no idioma do código** é o identificador.
Glossário em português registra o mapa (`Fatura → Invoice`, _Avoid_: nota,
boleto) e quem entra no código é `Invoice` em repo inglês. Sem glossário,
use o termo que o repo já usa; não invente sinônimo por tarefa.

## GO-NAME-04 — Inglês por padrão; repo consistente vence em silêncio

**Regra:** identificador, pacote, arquivo, teste, comentário e godoc em
inglês; repo novo nasce em inglês. Português só onde o repo já o usa
consistentemente (vence sem declaração na entrega) ou na borda do usuário
final (UI, bot, contrato publicado, schema aplicado). Não imite o português
da conversa nem desta skill. Misturar idiomas no mesmo pacote é defeito.
