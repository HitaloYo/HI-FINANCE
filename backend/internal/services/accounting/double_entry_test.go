package accounting

import (
	"testing"
)

func TestValidateAndCalculate_Sucesso(t *testing.T) {
	req := &BatchTransactionRequest{
		Descricao:         "Compras Supermercado",
		DataTransacao:     "2026-11-06",
		MesReferencia:     "2026-11",
		TotalInstallments: 1,
		Itens: []ItemRevisaoDTO{
			{
				Descricao:          "Item Individual Eu",
				Quantidade:         1,
				ValorTotalCentavos: 5000,
				Categoria:          "Alimentação / Mercado",
				Splits: []ItemSplitDTO{
					{Nome: "Eu", ValorCentavos: 5000},
				},
			},
			{
				Descricao:          "Item Dividido com Amigo",
				Quantidade:         1,
				ValorTotalCentavos: 10000,
				Categoria:          "Alimentação / Mercado",
				Splits: []ItemSplitDTO{
					{Nome: "Eu", ValorCentavos: 5000},
					{Nome: "Lucas", ValorCentavos: 5000},
				},
			},
		},
	}

	calc, err := ValidateAndCalculate(req)
	if err != nil {
		t.Fatalf("Esperava sucesso, mas obteve erro: %v", err)
	}

	if calc.ValorTotalGeral != 15000 {
		t.Errorf("Esperava total de 15000 centavos, obteve %d", calc.ValorTotalGeral)
	}
	if calc.TotalUsuarioCentavos != 10000 {
		t.Errorf("Esperava total do usuário de 10000 centavos, obteve %d", calc.TotalUsuarioCentavos)
	}
	if calc.RateioPorAmigo["Lucas"] != 5000 {
		t.Errorf("Esperava rateio do Lucas de 5000 centavos, obteve %d", calc.RateioPorAmigo["Lucas"])
	}
}

func TestValidateAndCalculate_FalhaDivergencia(t *testing.T) {
	req := &BatchTransactionRequest{
		Descricao:         "Erro no split",
		DataTransacao:     "2026-11-06",
		MesReferencia:     "2026-11",
		TotalInstallments: 1,
		Itens: []ItemRevisaoDTO{
			{
				Descricao:          "Item Divergente",
				Quantidade:         1,
				ValorTotalCentavos: 10000,
				Categoria:          "Alimentação",
				Splits: []ItemSplitDTO{
					{Nome: "Eu", ValorCentavos: 4000},
					{Nome: "Mariana", ValorCentavos: 4000}, // Soma 8000 != 10000
				},
			},
		},
	}

	_, err := ValidateAndCalculate(req)
	if err == nil {
		t.Fatalf("Deveria falhar devido à divergência de rateio")
	}
}
