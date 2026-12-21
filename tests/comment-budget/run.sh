#!/bin/sh
# Regressão do comment-budget.sh: sh tests/comment-budget/run.sh
set -u
script="skills/spec-vet/scripts/comment-budget.sh"
fail=0
check() { # nome esperado_exit diff
  printf '%s\n' "$3" | sh "$script" >/tmp/cb.out 2>/dev/null; got=$?
  if [ "$got" -ne "$2" ]; then echo "FAIL $1: exit=$got esperado=$2 ($(cat /tmp/cb.out))"; fail=1;
  else echo "ok $1: $(cat /tmp/cb.out)"; fi
}
hdr='diff --git a/a.go b/a.go
+++ b/a.go'
# 1 arquivo pequeno de API: 3 godoc, 6 código, teto 2+2+0=4
check um-arquivo-api 0 "$hdr
+// Package a does x.
+package a
+// F does x.
+func F() {}
+// G does x.
+func G() {}"
# 2 arquivos pequenos: 6 comentários, teto 2+4+0=6
check dois-arquivos 0 "$hdr
+// Package a does x.
+package a
+// F does x.
+func F() {}
diff --git a/b.go b/b.go
+++ b/b.go
+// Package b does x.
+package b
+// G does x.
+func G() {}"
# package comment não é interno (interno=0 acima já prova); interno estoura
check interno-estoura 1 "$hdr
+package a
+func F() {
+// narra um
+// narra dois
+x := 1
+_ = x
+}"
# bloco /* */ conta linha a linha e estoura
check bloco-conta-linhas 1 "$hdr
+package a
+/* um
+dois
+tres
+quatro
+cinco */
+func F() {}"
# diretiva //go: fora da conta
check diretiva-fora 0 "$hdr
+//go:build linux
+package a
+func F() {}"
# godoc excessivo estoura total
check godoc-excessivo 1 "$hdr
+package a
+// F um.
+// F dois.
+// F tres.
+// F quatro.
+// F cinco.
+func F() {}"
# teste fora dos dois lados
check teste-fora 0 'diff --git a/a_test.go b/a_test.go
+++ b/a_test.go
+// um
+// dois
+// tres
+// quatro
+// cinco
+// seis
+func TestF(t *testing.T) {}'
exit $fail
