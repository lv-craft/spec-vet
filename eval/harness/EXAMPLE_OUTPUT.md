# Saída do harness sobre o exemplo

Capturada em 17/12/2026 com go1.25.5, a partir de `eval/harness/`:

```sh
$ go run . example
spec-vet harness — métricas determinísticas (PROTOCOL.md §6.2–6.3)
raiz: example · arquivos: 2

example/clean.go
  linhas: total=16 brancas=1 LOC=12
  comentários: total=3 (doc exportado=2, não-doc=1) inline=0
  densidade/100 LOC: total=25.0 não-doc=8.3 inline=0.0
  identificadores=17 genéricos=0 (0.0/100 identificadores)
  símbolos exportados=1 [InvoiceTotal]

example/verbose.go
  linhas: total=40 brancas=2 LOC=18
  comentários: total=20 (doc exportado=11, não-doc=9) inline=1
  densidade/100 LOC: total=111.1 não-doc=50.0 inline=5.6
  identificadores=30 genéricos=23 (76.7/100 identificadores) [data×2 helper×2 info×1 item×2 obj×2 result×5 temp×2 value×7]
  símbolos exportados=2 [DataManager ProcessData]

AGREGADO
  linhas: total=56 brancas=3 LOC=30
  comentários: total=23 (doc exportado=13, não-doc=10) inline=1
  densidade/100 LOC: total=76.7 não-doc=33.3 inline=3.3
  identificadores=47 genéricos=23 (48.9/100 identificadores) [data×2 helper×2 info×1 item×2 obj×2 result×5 temp×2 value×7]
  símbolos exportados=3 [DataManager InvoiceTotal ProcessData]
```

Contraste esperado: `verbose.go` (estilo IA verboso/genérico) tem densidade
não-doc e taxa de nomes genéricos muito maiores que `clean.go`, que faz a
mesma conta de fatura. Doc de exportado é contado à parte nos dois.
