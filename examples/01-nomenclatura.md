# Exemplo 1 — Nomenclatura genérica → nomes de domínio

**A regra:** nome responde "o quê do domínio", não "que tipo de coisa é".
Teste de bolso: se o nome continuaria certo em qualquer outro programa, ele
está genérico demais. `data`, `result`, `info`, `temp`, `manager`, `helper` e
`processor` são os suspeitos de sempre — quando existe nome do domínio
disponível, eles estão proibidos.

A tarefa: somar o total tributável de uma nota fiscal, com desconto de 10%
sobre cada item tributável.

## Antes

Compila, passa no teste — e não diz nada. Para saber o que `Process` faz, o
leitor precisa decodificar `Flag`, `Value` e o `0.9` solto.

```go
package billing

type Data struct {
	Value float64
	Flag  bool
}

func Process(data []Data) float64 {
	result := 0.0
	for _, item := range data {
		if item.Flag {
			temp := item.Value * 0.9
			result += temp
		}
	}
	return result
}
```

Problemas, um por nome:

- `Data`, `Value`, `Flag`, `item`, `temp`, `result`: nenhum carrega o domínio.
  `Flag` é o pior — obriga o leitor a caçar quem preenche a struct para
  descobrir o que o booleano significa.
- `Process`: verbo genérico. Processa o quê, devolve o quê?
- `float64` para dinheiro e `0.9` mágico: o nome não diz a unidade nem a
  regra, então o tipo e a constante também não dizem.

## Depois

Mesma lógica, nomes do domínio. Quem lê a assinatura já sabe o contrato; quem
lê o corpo não precisa de comentário nenhum.

```go
package billing

// InvoiceLine é um item de nota fiscal. AmountCents é o valor bruto do item,
// em centavos, antes de qualquer desconto.
type InvoiceLine struct {
	AmountCents int64
	Taxable     bool
}

// TaxableTotalCents soma os itens tributáveis da nota aplicando o desconto de
// 10% previsto para item tributável. Itens não tributáveis ficam fora da soma.
func TaxableTotalCents(lines []InvoiceLine) int64 {
	const taxableDiscountPercent = 10

	var taxableTotalCents int64
	for _, line := range lines {
		if !line.Taxable {
			continue
		}
		discountCents := line.AmountCents * taxableDiscountPercent / 100
		taxableTotalCents += line.AmountCents - discountCents
	}
	return taxableTotalCents
}
```

O que mudou além dos nomes — e por causa deles:

- `Taxable` no lugar de `Flag`: o booleano se explica sozinho no `if`.
- Dinheiro em `int64` de centavos, com a unidade no nome (`AmountCents`,
  `TaxableTotalCents`): some o erro de arredondamento de `float64` e some a
  dúvida "isso está em reais ou centavos?".
- O `0.9` virou `taxableDiscountPercent = 10`: a regra de negócio ganhou nome
  e lugar único para mudar.
- Nenhum comentário narrando o código foi necessário. Os dois comentários que
  restaram são de contrato (o que a função garante e o que fica fora da soma).

Escopo curto continua tolerando nome curto — `i`, `err`, `ctx` e receiver de
uma ou duas letras são idioma Go, não nome genérico. A regra morde onde o
escopo é longo ou o nome é exportado: é aí que `result` custa uma leitura
inteira do corpo da função para ser entendido.
