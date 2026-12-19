# Referência Go — nomenclatura

Cards curtos, lidos sob demanda. Nome é a documentação que nunca sai de
sincronia com o código — por isso nome genérico é defeito, não estilo.

## GO-NAME-01 — Nome responde "o quê do domínio", não "que tipo de coisa é"

**Regra:** proibido por padrão, quando existe nome de domínio disponível:
`data`, `info`, `result`, `temp`, `value`, `item`, `obj`, `manager`,
`helper`, `utils`, `processor`, `handler`/`service` sem domínio. Teste de
bolso: **se o nome continuaria certo em qualquer outro programa, ele está
genérico demais.**
**Porquê:** nome genérico obriga o leitor a reconstruir o significado a cada
uso — e obriga o autor a narrar com comentário o que o nome não disse.

```go
// ruim
data := filter(result)
// bom
pendingOrders := filterUnpaid(orders)
```

**Fonte:** [Google Go Style Guide — Best Practices](https://google.github.io/styleguide/go/best-practices.html), § Naming; política do spec-vet (núcleo, `core/comments.md` na raiz do repo).

## GO-NAME-02 — Comprimento do nome acompanha o tamanho do escopo

**Regra:** escopo de poucas linhas tolera `i`, `err`, `ctx`, `ok`; variável
que vive a função inteira ou é campo/parâmetro público tem nome completo
(`invoiceTotalCents`, não `tot`). Receiver: 1–2 letras, consistente em todos
os métodos do tipo.
**Porquê:** nome curto em escopo longo cobra pedágio de memória do leitor;
nome longo em escopo curto é ruído visual. O linter `varnamelen` pega o
extremo mecânico; o resto é julgamento na revisão do diff.

**Fonte:** [Google Go Style Guide — Decisions](https://google.github.io/styleguide/go/decisions.html), § Naming / Receiver names; [Effective Go](https://go.dev/doc/effective_go), § Names.

## GO-NAME-03 — Initialisms em caixa alta consistente: `ID`, `URL`, `HTTP`

**Regra:** `userID`, `parseURL`, `httpClient` (sigla no início segue a caixa
do identificador); nunca `userId`, `Url`, `HttpClient`. Sigla fora da lista
consagrada segue o uso do domínio, mas consistentemente.
**Porquê:** `Id`/`ID` misturados no mesmo pacote fazem busca e leitura
tropeçarem; a convenção é verificável mecanicamente (`staticcheck` ST1003).

**Fonte:** [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments), § Initialisms; [staticcheck ST1003](https://staticcheck.dev/docs/checks/#ST1003).

## GO-NAME-04 — Sem stuttering e sem pacote-lixeira

**Regra:** `user.Name`, não `user.UserName`; `invoice.Total`, não
`invoice.InvoiceTotal`. Pacote tem nome curto, minúsculo, do domínio —
`util`, `utils`, `common`, `helpers`, `misc` são proibidos: pacote que não
sabe o que contém vira depósito de tudo.
**Porquê:** o nome do pacote já é o prefixo em todo uso; repetir é ruído.
Pacote-lixeira destrói a fronteira que justificaria o pacote existir.

**Fonte:** [Effective Go](https://go.dev/doc/effective_go), § Package names; [Google Go Style Guide — Decisions](https://google.github.io/styleguide/go/decisions.html), § Package names.

## GO-NAME-05 — Erro sentinel `ErrX`, tipo de erro `XError`, booleano afirmativo

**Regra:** `ErrNotFound`, `type CardDeclinedError struct{...}`. Booleano
nomeia o estado verdadeiro sem negação embutida: `enabled`, `paid`, não
`notDisabled`, `isNotPaid` — negação dupla em `if !notDisabled` é bug
esperando acontecer.
**Porquê:** prefixo/sufixo tornam o papel visível no uso e verificáveis pelo
linter (`errname`); booleano afirmativo lê como frase na condição.

**Fonte:** [Google Go Style Guide — Decisions](https://google.github.io/styleguide/go/decisions.html), § Naming; linter `errname` na config do spec-vet.

## GO-NAME-06 — Termo do glossário é o nome no código

**Regra:** se o projeto tem `GLOSSARY.md`, o termo canônico vira identificador
e sinônimo da lista `_Avoid_:` não entra em código novo. Sem glossário, use o
termo que o domínio já usa no repositório — não invente sinônimo por tarefa.
**Porquê:** dois nomes para o mesmo conceito partem a busca, a conversa e o
modelo mental do time em dois.

**Fonte:** política do spec-vet (núcleo, glossário preguiçoso).

## GO-NAME-07 — Identificador em inglês por padrão; português só na borda

**Regra:** identificador, nome de pacote, nome de arquivo, nome de
teste/subteste, comentário e godoc nascem **em inglês**; repositório novo
nasce em inglês. Português só onde o repositório já o usa de forma
consistente (convenção vigente vence e é declarada na entrega) ou na borda
voltada ao usuário final: texto de UI, mensagem de bot, contrato de API já
publicado, schema já aplicado. O idioma da conversa com o usuário — e o
desta skill — não é o idioma do código; não imite o português das
instruções. Misturar idiomas no mesmo pacote é defeito.
**Porquê:** ecossistema, stdlib, busca e contratação falam inglês; e em uso
real a ausência desta regra fez o agente escrever código em português por
imitação das instruções (defeito reportado pelo mantenedor).

**Fonte:** política do spec-vet (idioma do código).
