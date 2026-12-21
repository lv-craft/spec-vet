#!/bin/sh
# comment-budget.sh — mede o orçamento TOTAL de comentários de um diff Go.
# Uso: git diff -U0 <base> -- '*.go' | sh comment-budget.sh
# Regra (SKILL.md §4): total (godoc+interno+pacote+campo) <= 2 + 2/arquivo
# + 8% do código novo; interno <= max(1, 2%). Exit 1 se estourar: apague,
# desexporte ou inline; não justifique. Exceção de conteúdo (restrição
# externa com fonte) conta como qualquer outra.
# Definições: só linhas adicionadas fora de _test.go (teste fora dos dois
# lados). Comentário: linha só-comentário (//, /* */, cada linha do bloco)
# ou trailing " //". Diretiva //go: não é comentário. Código: adicionada
# não-branca, não só-comentário, exceto fechamento sozinho. Interno é
# estimativa por adjacência: bloco não seguido de declaração (func/type/
# var/const/package/campo exportado). Aproximação conservadora: erra para
# comentar menos. Allowance por arquivo protege diff pequeno de API; taxa
# marginal baixa impede inflar código para comprar comentário.
set -eu
awk '
  /^\+\+\+ / {
    file = substr($0, 5); sub(/^b\//, "", file)
    intest = (file ~ /_test\.go$/); pending = 0; inblock = 0
    if (!intest && file ~ /\.go$/) files++
    next
  }
  /^diff --git/ { pending = 0; inblock = 0; next }
  /^\+/ && !/^\+\+\+/ {
    line = substr($0, 2); trimmed = line; sub(/^[ \t]+/, "", trimmed)
    if (trimmed == "") { pending = 0; next }
    if (trimmed ~ /^\/\/go:/) next
    if (inblock) {
      if (intest) testcomments++; else { comments++; pending++ }
      if (trimmed ~ /\*\//) inblock = 0
      next
    }
    iscomment = (trimmed ~ /^\/\// || trimmed ~ /^\/\*/)
    if (iscomment) {
      if (intest) testcomments++; else { comments++; pending++ }
      if (trimmed ~ /^\/\*/ && trimmed !~ /\*\//) inblock = 1
      next
    }
    if (pending > 0) {
      isdecl = (trimmed ~ /^(func|type|var|const|package)[ \t(]/ || trimmed ~ /^[A-Z][A-Za-z0-9_]*[ \t]/)
      if (!isdecl) internal += pending
      pending = 0
    }
    if (trimmed ~ /^[})\]]+$/) next
    if (intest) testcode++; else code++
    if (line ~ /[ \t]\/\//) {
      if (intest) testcomments++; else { comments++; internal++ }
    }
    next
  }
  { pending = 0 }
  END {
    if (pending > 0) internal += pending
    budget = 2 + 2 * files + int(code * 8 / 100)
    internalbudget = int(code * 2 / 100); if (internalbudget < 1) internalbudget = 1
    printf "comments=%d internal~%d code=%d files=%d budget=%d internal_budget=%d", comments, internal, code, files, budget, internalbudget
    if (testcode > 0 || testcomments > 0) printf " (tests: comments=%d code=%d, fora do orcamento)", testcomments, testcode
    printf "\n"
    if (comments > budget || internal > internalbudget) {
      print "OVER BUDGET: apague comentario, desexporte ou inline ate caber; nao justifique." > "/dev/stderr"
      exit 1
    }
  }
'
