# Referência Go — erros (wrap uma vez, sentinel só com chamador)

Leia quando vai criar sentinel/tipo novo ou mudar semântica de erro.

## GO-ERR-01 — Trate uma vez; wrap uma vez, onde há contexto novo

**Regra:** quem retorna não loga; quem loga (a borda) não retorna. Wrap com
`fmt.Errorf("...: %w", err)` **uma vez**, na camada que acrescenta dado que
só ela conhece (ID, operação). Camada que só repassa retorna `err` puro —
wrap em cada nível com a mesma frase crescendo é volta, não contexto.
Mensagem minúscula, sem pontuação final, sem "failed to" empilhado.
**Porquê:** contexto repetido não informa e polui o log; a borda sabe o
contexto final.

## GO-ERR-02 — Sentinel só se alguém faz `errors.Is` nele hoje

**Regra:** sentinel para identidade que o chamador distingue agora; tipo com
campos quando ele reage a dados. Sem chamador que ramifique, retorne erro
descritivo e não crie API pública nova para o futuro. Comparação via
`errors.Is/As`, nunca `==` em erro envolvido nem string. Sem `panic` em
biblioteca; `log.Fatal`/`os.Exit` só em `main`.

## GO-ERR-03 — Erro ignorado: `_ =` explícito, comentário só se não óbvio

**Regra:** descarte com `_ =` (o linter cobra a decisão). Porquê escrito só
quando um leitor competente estranharia (`Close` após drenar o corpo é
óbvio e dispensa comentário — e comentário trailing conta no orçamento).
