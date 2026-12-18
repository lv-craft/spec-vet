package example

// DataManager é a estrutura responsável por gerenciar os dados
// relacionados ao processamento dos valores da fatura. Ela contém
// as informações necessárias para que o processamento aconteça
// de forma correta e organizada dentro do sistema.
type DataManager struct {
	// Info contém as informações gerais do processamento.
	Info string
	// Value contém o valor principal que será processado.
	Value float64
}

// ProcessData é a função responsável por processar os dados
// recebidos como parâmetro. Ela recebe uma lista de itens,
// calcula o resultado final aplicando o desconto e o imposto,
// e retorna o valor resultante do processamento realizado.
// Caso a lista esteja vazia, o retorno será zero.
func ProcessData(data []float64, helper float64) float64 {
	// Inicializa a variável que vai guardar o resultado.
	result := 0.0
	// Percorre todos os itens da lista de dados recebida.
	for _, item := range data {
		// Soma o valor do item atual ao resultado acumulado.
		result = result + item
	}
	// Cria uma variável temporária para o desconto.
	temp := result * helper // calcula o desconto sobre o resultado
	// Subtrai o desconto do resultado para obter o valor final.
	value := result - temp
	// Verifica se o valor é maior que zero.
	if value > 0 {
		// Aplica o imposto de dez por cento sobre o valor.
		obj := value * 0.10
		// Soma o imposto ao valor para fechar o cálculo.
		value = value + obj
	}
	// Retorna o valor final do processamento.
	return value
}
