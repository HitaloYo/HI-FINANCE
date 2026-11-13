package accounting

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
	"rh-digital/internal/models"
)

// ItemSplitDTO representa a fatia de um item atribuída a um terceiro ou ao próprio usuário.
type ItemSplitDTO struct {
	Nome          string `json:"nome"`
	ValorCentavos int64  `json:"valorCentavos"`
}

// ItemRevisaoDTO representa uma linha de item da tela de revisão.
type ItemRevisaoDTO struct {
	Descricao          string         `json:"descricao"`
	Quantidade         int            `json:"quantidade"`
	ValorTotalCentavos int64          `json:"valorTotalCentavos"`
	Categoria          string         `json:"categoria"`
	Splits             []ItemSplitDTO `json:"splits"`
}

// BatchTransactionRequest é o payload final submetido pelo ecrã de revisão.
type BatchTransactionRequest struct {
	Descricao         string           `json:"descricao"`
	DataTransacao     string           `json:"dataTransacao"` // YYYY-MM-DD
	MesReferencia     string           `json:"mesReferencia"` // YYYY-MM
	ReceiptURL        string           `json:"receiptUrl"`
	JobID             string           `json:"jobId"`
	OrigemTipo        string           `json:"origemTipo"`   // "CARTEIRA" | "CARTAO"
	CarteiraNome      string           `json:"carteiraNome"` // "Livre" | "VA" | "VR" | "VT"
	CreditCardID      *uint            `json:"creditCardId"`
	TotalInstallments int              `json:"totalInstallments"` // 1 a 12
	Itens             []ItemRevisaoDTO `json:"itens"`
}

// CalculationResult armazena o resultado consolidado da validação de partidas dobradas.
type CalculationResult struct {
	ValorTotalGeral      int64
	TotalUsuarioCentavos int64
	RateioPorAmigo       map[string]int64
}

// ValidateAndCalculate valida a integridade dos splits e calcula débitos e créditos.
func ValidateAndCalculate(req *BatchTransactionRequest) (*CalculationResult, error) {
	var totalGeral int64
	var totalUsuario int64
	rateioAmigos := make(map[string]int64)

	for _, it := range req.Itens {
		totalGeral += it.ValorTotalCentavos
		if len(it.Splits) == 0 {
			totalUsuario += it.ValorTotalCentavos
			continue
		}

		var somaItem int64
		for _, sp := range it.Splits {
			somaItem += sp.ValorCentavos
			nome := strings.TrimSpace(sp.Nome)
			if nome == "" || strings.EqualFold(nome, "eu") {
				totalUsuario += sp.ValorCentavos
			} else {
				rateioAmigos[nome] += sp.ValorCentavos
			}
		}

		if somaItem != it.ValorTotalCentavos {
			return nil, fmt.Errorf("rateio do item '%s' diverge do total do item", it.Descricao)
		}
	}

	if totalGeral <= 0 {
		return nil, fmt.Errorf("valor total deve ser maior que zero")
	}

	var totalAmigos int64
	for _, v := range rateioAmigos {
		totalAmigos += v
	}

	if totalUsuario+totalAmigos != totalGeral {
		return nil, fmt.Errorf("violação de partidas dobradas: soma de parcelas diverge do total")
	}

	return &CalculationResult{
		ValorTotalGeral:      totalGeral,
		TotalUsuarioCentavos: totalUsuario,
		RateioPorAmigo:       rateioAmigos,
	}, nil
}

// ObterContaOrigem localiza a conta contábil de crédito baseada no método de pagamento.
func ObterContaOrigem(tx *gorm.DB, tipo, carteira string) models.Account {
	var acc models.Account
	if tipo == "CARTAO" {
		if err := tx.Where("codigo = ?", "2.1.01").First(&acc).Error; err == nil {
			return acc
		}
	}
	cod := "1.1.01"
	switch carteira {
	case "VA":
		cod = "1.1.02"
	case "VR":
		cod = "1.1.03"
	case "VT":
		cod = "1.1.04"
	}
	if err := tx.Where("codigo = ?", cod).First(&acc).Error; err == nil {
		return acc
	}
	tx.First(&acc)
	return acc
}

// ObterContaDespesa localiza a conta padrão de débito para despesas.
func ObterContaDespesa(tx *gorm.DB) models.Account {
	var acc models.Account
	if err := tx.Where("codigo = ?", "3.1.01").First(&acc).Error; err == nil {
		return acc
	}
	tx.Where("tipo = ?", models.AccountTypeExpense).First(&acc)
	return acc
}

// ObterOuCriarContaAmigo resolve ou inicializa a conta dinâmica de devedor (Ativo).
func ObterOuCriarContaAmigo(tx *gorm.DB, amigo string) models.Account {
	nomeAmigo := strings.TrimSpace(amigo)
	slug := strings.ToLower(strings.ReplaceAll(nomeAmigo, " ", "_"))
	codigo := "1.1.05." + slug

	var acc models.Account
	if err := tx.Where("codigo = ? OR pessoa_associada = ?", codigo, nomeAmigo).First(&acc).Error; err == nil {
		return acc
	}

	acc = models.Account{
		Codigo:          codigo,
		Nome:            "Ativo: Contas a Receber: " + nomeAmigo,
		Tipo:            models.AccountTypeAsset,
		PessoaAssociada: nomeAmigo,
		SaldoCentavos:   0,
		Ativa:           true,
	}
	tx.Create(&acc)
	return acc
}
