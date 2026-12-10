package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"hi-finance/internal/models"
	"hi-finance/internal/services/finance"
)

func TestIntegracao_FluxoReceitaDespesaEResumo(t *testing.T) {
	app, _ := novoAppIntegracao(t)

	status, _ := requisicaoJSON(t, app, http.MethodPost, "/api/finance/incomes", map[string]any{
		"descricao":         "Salario Mensal",
		"valorCentavos":     500000,
		"tipo":              "Fixa",
		"categoriaCarteira": "Salario",
		"diaRecebimento":    5,
		"mesReferencia":     "2026-12",
		"recebido":          true,
	})
	if status != http.StatusCreated {
		t.Fatalf("esperava 201 ao criar renda, obteve %d", status)
	}

	status, body := requisicaoJSON(t, app, http.MethodPost, "/api/finance/expenses", map[string]any{
		"descricao":             "Supermercado",
		"categoria":             "Alimentação / Mercado",
		"quantidade":            2,
		"valorUnitarioCentavos": 12500,
		"metodoCarteira":        "Livre",
		"dataVencimento":        "2026-12-10",
		"mesReferencia":         "2026-12",
		"quitada":               false,
	})
	if status != http.StatusCreated {
		t.Fatalf("esperava 201 ao criar despesa, obteve %d (%s)", status, string(body))
	}

	var criada models.Expense
	if err := json.Unmarshal(body, &criada); err != nil {
		t.Fatal(err)
	}
	if criada.ValorTotalCentavos != 25000 {
		t.Fatalf("esperava valorTotalCentavos=25000, obteve %d", criada.ValorTotalCentavos)
	}

	status, _ = requisicaoJSON(t, app, http.MethodPatch, fmt.Sprintf("/api/finance/expenses/%d/toggle-paid", criada.ID), nil)
	if status != http.StatusOK {
		t.Fatalf("esperava 200 ao quitar despesa, obteve %d", status)
	}

	status, body = requisicaoJSON(t, app, http.MethodGet, "/api/finance/summary?month=2026-12", nil)
	if status != http.StatusOK {
		t.Fatalf("esperava 200 no resumo, obteve %d", status)
	}

	var resumo finance.SummaryResponse
	if err := json.Unmarshal(body, &resumo); err != nil {
		t.Fatal(err)
	}
	if resumo.SaldoLivre != 475000 {
		t.Errorf("esperava saldoLivre=475000, obteve %d", resumo.SaldoLivre)
	}
	if resumo.TotalDespesasMes != 25000 {
		t.Errorf("esperava totalDespesasMes=25000, obteve %d", resumo.TotalDespesasMes)
	}
}

func TestIntegracao_ValidacaoErrosHTTP(t *testing.T) {
	app, _ := novoAppIntegracao(t)

	casos := []struct {
		nome   string
		method string
		path   string
		body   any
		want   int
	}{
		{"despesa sem descricao", http.MethodPost, "/api/finance/expenses", map[string]any{"descricao": "   ", "valorUnitarioCentavos": 1000}, http.StatusBadRequest},
		{"renda com valor negativo", http.MethodPost, "/api/finance/incomes", map[string]any{"descricao": "Bonus", "valorCentavos": -50}, http.StatusBadRequest},
		{"cartao sem nome", http.MethodPost, "/api/finance/cards", map[string]any{"nome": ""}, http.StatusBadRequest},
		{"quitar despesa inexistente", http.MethodPatch, "/api/finance/expenses/99999/toggle-paid", nil, http.StatusNotFound},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			status, _ := requisicaoJSON(t, app, c.method, c.path, c.body)
			if status != c.want {
				t.Errorf("%s: esperava HTTP %d, obteve %d", c.nome, c.want, status)
			}
		})
	}
}

func TestIntegracao_CartaoFaturaSincronizaDespesa(t *testing.T) {
	app, _ := novoAppIntegracao(t)

	status, body := requisicaoJSON(t, app, http.MethodPost, "/api/finance/cards", map[string]any{
		"nome":           "Nubank QA",
		"bandeira":       "Mastercard",
		"ultimosDigitos": "4321",
		"limiteCentavos": 400000,
		"diaFechamento":  8,
		"diaVencimento":  15,
		"corHex":         "#820ad1",
	})
	if status != http.StatusCreated {
		t.Fatalf("esperava 201 ao criar cartao, obteve %d", status)
	}
	var card models.CreditCard
	if err := json.Unmarshal(body, &card); err != nil {
		t.Fatal(err)
	}

	status, body = requisicaoJSON(t, app, http.MethodPost, fmt.Sprintf("/api/finance/cards/%d/invoices", card.ID), map[string]any{
		"mesReferencia":    "2026-12",
		"valorCentavos":    89000,
		"paga":             false,
		"sincronizarConta": true,
	})
	if status != http.StatusOK {
		t.Fatalf("esperava 200 ao lancar fatura, obteve %d (%s)", status, string(body))
	}
	var fatura models.CreditCardInvoice
	if err := json.Unmarshal(body, &fatura); err != nil {
		t.Fatal(err)
	}
	if fatura.ExpenseID == nil {
		t.Fatalf("esperava fatura sincronizada com despesa, expenseId veio nil")
	}

	status, _ = requisicaoJSON(t, app, http.MethodPatch, fmt.Sprintf("/api/finance/invoices/%d/toggle-paid", fatura.ID), nil)
	if status != http.StatusOK {
		t.Fatalf("esperava 200 ao quitar fatura, obteve %d", status)
	}

	status, body = requisicaoJSON(t, app, http.MethodGet, "/api/finance/expenses?month=2026-12", nil)
	if status != http.StatusOK {
		t.Fatalf("esperava 200 ao listar despesas, obteve %d", status)
	}
	var despesas []models.Expense
	if err := json.Unmarshal(body, &despesas); err != nil {
		t.Fatal(err)
	}
	if len(despesas) != 1 || !despesas[0].Quitada || despesas[0].ValorTotalCentavos != 89000 {
		t.Fatalf("despesa sincronizada inesperada: %+v", despesas)
	}

	// Caminho reverso: editar valor e alternar quitacao na despesa deve atualizar a fatura do cartao
	status, _ = requisicaoJSON(t, app, http.MethodPut, fmt.Sprintf("/api/finance/expenses/%d", despesas[0].ID), map[string]any{
		"descricao":             despesas[0].Descricao,
		"categoria":             despesas[0].Categoria,
		"quantidade":            1,
		"valorUnitarioCentavos": 95000,
		"metodoCarteira":        "Livre",
		"dataVencimento":        despesas[0].DataVencimento,
		"mesReferencia":         "2026-12",
		"quitada":               false,
	})
	if status != http.StatusOK {
		t.Fatalf("esperava 200 ao atualizar despesa da fatura, obteve %d", status)
	}
	status, _ = requisicaoJSON(t, app, http.MethodPatch, fmt.Sprintf("/api/finance/expenses/%d/toggle-paid", despesas[0].ID), nil)
	if status != http.StatusOK {
		t.Fatalf("esperava 200 ao quitar despesa da fatura, obteve %d", status)
	}

	status, body = requisicaoJSON(t, app, http.MethodGet, "/api/finance/cards?month=2026-12", nil)
	if status != http.StatusOK {
		t.Fatalf("esperava 200 ao listar cartoes, obteve %d", status)
	}
	var cartoes []models.CreditCard
	if err := json.Unmarshal(body, &cartoes); err != nil {
		t.Fatal(err)
	}
	if len(cartoes) != 1 || len(cartoes[0].Invoices) != 1 || cartoes[0].Invoices[0].ValorCentavos != 95000 || !cartoes[0].Invoices[0].Paga {
		t.Fatalf("fatura nao sincronizou com a edicao/quitacao da despesa: %+v", cartoes)
	}
}

func TestIntegracao_PartidasDobradasERateioDevedores(t *testing.T) {
	app, _ := novoAppIntegracao(t)

	status, body := requisicaoJSON(t, app, http.MethodPost, "/api/transactions/batch", map[string]any{
		"descricao":         "Jantar Equipe",
		"dataTransacao":     "2026-12-06",
		"mesReferencia":     "2026-12",
		"origemTipo":        "CARTEIRA",
		"carteiraNome":      "Livre",
		"totalInstallments": 2,
		"itens": []map[string]any{
			{
				"descricao":          "Conta Restaurante",
				"quantidade":         1,
				"valorTotalCentavos": 20000,
				"categoria":          "Alimentação / Mercado",
				"splits": []map[string]any{
					{"nome": "Eu", "valorCentavos": 10000},
					{"nome": "Lucas", "valorCentavos": 10000},
				},
			},
		},
	})
	if status != http.StatusCreated {
		t.Fatalf("esperava 201 no lancamento em lote, obteve %d (%s)", status, string(body))
	}

	status, body = requisicaoJSON(t, app, http.MethodGet, "/api/finance/expenses", nil)
	if status != http.StatusOK {
		t.Fatalf("esperava 200 ao consultar despesas, obteve %d", status)
	}
	var despesas []models.Expense
	if err := json.Unmarshal(body, &despesas); err != nil {
		t.Fatal(err)
	}
	if len(despesas) != 2 {
		t.Fatalf("esperava 2 parcelas geradas, obteve %d", len(despesas))
	}

	status, body = requisicaoJSON(t, app, http.MethodGet, "/api/accounts/debtors", nil)
	if status != http.StatusOK {
		t.Fatalf("esperava 200 ao consultar devedores, obteve %d", status)
	}
	var devedores []models.Account
	if err := json.Unmarshal(body, &devedores); err != nil {
		t.Fatal(err)
	}
	if len(devedores) != 1 || devedores[0].PessoaAssociada != "Lucas" || devedores[0].SaldoCentavos != 10000 {
		t.Fatalf("devedor inesperado: %+v", devedores)
	}
}
