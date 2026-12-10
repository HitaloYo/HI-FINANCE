package finance

import (
	"testing"
	"time"

	"hi-finance/internal/models"
)

func TestCalcularSaudeFinanceira_OrcamentoGitmanESobrevivenciaKiyosaki(t *testing.T) {
	db := novoBancoResumo(t)

	// Historico de 2 meses anteriores para media real de despesas (1800 e 1400 -> media 1600)
	db.Create(&models.Expense{
		Descricao: "Gasto Out", Categoria: "Gastos Avulsos / Compras", Quantidade: 1,
		ValorUnitarioCentavos: 140000, ValorTotalCentavos: 140000, MetodoCarteira: "Livre",
		DataVencimento: "2026-10-15", MesReferencia: "2026-10", Quitada: true,
	})
	db.Create(&models.Expense{
		Descricao: "Gasto Nov", Categoria: "Gastos Avulsos / Compras", Quantidade: 1,
		ValorUnitarioCentavos: 180000, ValorTotalCentavos: 180000, MetodoCarteira: "Livre",
		DataVencimento: "2026-11-15", MesReferencia: "2026-11", Quitada: true,
	})

	incomes := []models.Income{
		{ID: 1, Descricao: "Salario", ValorCentavos: 240000, CategoriaCarteira: "Salario", MesReferencia: "2026-12", Recebido: true},
		{ID: 2, Descricao: "Extra", ValorCentavos: 10000, CategoriaCarteira: "Extra", MesReferencia: "2026-12", Recebido: false},
	}
	expenses := []models.Expense{
		{ID: 10, Descricao: "Fatura Nubank", Categoria: "Fatura do Cartão", ValorTotalCentavos: 50000, MetodoCarteira: "Livre", MesReferencia: "2026-12", Quitada: true},
		{ID: 11, Descricao: "iFood Lanches", Categoria: "Alimentação / Mercado", ValorTotalCentavos: 25000, MetodoCarteira: "Livre", MesReferencia: "2026-12", Quitada: true},
		{ID: 12, Descricao: "Uber", Categoria: "Transporte / Locomoção", ValorTotalCentavos: 18000, MetodoCarteira: "Livre", MesReferencia: "2026-12", Quitada: true},
		{ID: 13, Descricao: "Plano celular", Categoria: "Contas Fixas / Recorrentes", ValorTotalCentavos: 7000, MetodoCarteira: "Livre", MesReferencia: "2026-12", Quitada: false, RecorrenteMensal: true},
	}

	agora := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC) // 11 de 31 dias -> 20 dias restantes
	saude := calcularSaudeFinanceira(db, contextoSaude{
		Month:               "2026-12",
		SaldoAnteriorLivre:  60000,  // R$ 600,00
		SaldoLivre:          207000, // 600 + 2400 - 930 = 2070
		SaldoProjetadoLivre: 210000, // 600 + 2500 - 1000 = 2100
		SaldoVA:             89000,
		SaldoVT:             36000,
		TotalRendasLivre:    250000, // R$ 2.500,00
		TotalDespesasLivre:  100000, // R$ 1.000,00
		TotalReservado:      0,
		Incomes:             incomes,
		Expenses:            expenses,
		Config:              models.FinanceConfig{AtivaVA: true, AtivaVT: true, MetaPoupancaPercentual: 20, SaldoMinimoCaixaCentavos: 50000},
	}, agora)

	// Gitman Tabela 3.7: Excedente = SaldoProjetado (2100) - SaldoMinimo (500) = 1600
	if saude.ExcedenteCaixaCentavos != 160000 {
		t.Fatalf("esperava excedenteCaixa=160000, obteve %d", saude.ExcedenteCaixaCentavos)
	}
	// Kiyosaki Pague-se primeiro: 20% de 2500 = 500 -> livre para gastar = 1600 - 500 = 1100 / 20 dias = 55/dia
	if saude.MetaAporteMesCentavos != 50000 || saude.LivreParaGastarCentavos != 110000 || saude.TetoDiarioSeguroCentavos != 5500 {
		t.Fatalf("teto diario incorreto: meta=%d livre=%d diario=%d", saude.MetaAporteMesCentavos, saude.LivreParaGastarCentavos, saude.TetoDiarioSeguroCentavos)
	}
	// Sobrevivencia: 2070 / 1600 = 1.29 meses
	if saude.MesesSobrevivencia != 1.29 {
		t.Fatalf("esperava mesesSobrevivencia=1.29, obteve %.2f", saude.MesesSobrevivencia)
	}
	// Deve sugerir reserva, pague-se primeiro, vazamento VA e vazamento VT
	ids := map[string]bool{}
	for _, s := range saude.Sugestoes {
		ids[s.ID] = true
	}
	for _, esperado := range []string{"reserva-sobrevivencia", "pague-se-primeiro", "vazamento-va", "vazamento-vt"} {
		if !ids[esperado] {
			t.Errorf("esperava sugestao %q, geradas=%+v", esperado, saude.Sugestoes)
		}
	}
}

func TestCalcularSaudeFinanceira_AporteNaoPenalizaComprometimentoESaudavel(t *testing.T) {
	db := novoBancoResumo(t)

	expAporteID := uint(99)
	db.Create(&models.GoalDeposit{
		FuturePurchaseID: 1, MesReferencia: "2026-12", MetaSugeridaCentavos: 60000,
		ValorAportadoCentavos: 60000, ExpenseID: &expAporteID,
	})
	expenses := []models.Expense{
		{ID: 1, Descricao: "Aluguel", Categoria: "Contas Fixas / Recorrentes", ValorTotalCentavos: 80000, MetodoCarteira: "Livre", MesReferencia: "2026-12", Quitada: true, RecorrenteMensal: true},
		{ID: 2, Descricao: "Mercado", Categoria: "Alimentação / Mercado", ValorTotalCentavos: 70000, MetodoCarteira: "Livre", MesReferencia: "2026-12", Quitada: true},
		{ID: expAporteID, Descricao: "Aporte Reserva", Categoria: "Gastos Avulsos / Compras", ValorTotalCentavos: 60000, MetodoCarteira: "Livre", MesReferencia: "2026-12", Quitada: true},
	}

	agora := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	saude := calcularSaudeFinanceira(db, contextoSaude{
		Month:               "2026-12",
		SaldoAnteriorLivre:  100000,
		SaldoLivre:          190000,
		SaldoProjetadoLivre: 190000,
		TotalRendasLivre:    300000, // R$ 3.000
		TotalDespesasLivre:  210000, // 1500 consumo + 600 aporte
		TotalReservado:      600000, // R$ 6.000 reserva -> total 7.900 / 1.500 = 5.27 meses
		Expenses:            expenses,
		Config:              models.FinanceConfig{MetaPoupancaPercentual: 20, SaldoMinimoCaixaCentavos: 50000},
	}, agora)

	// Consumo real e 1500/3000 = 50% (nao 70%!), Pague-se primeiro = 20%, status saudavel
	if saude.ComprometimentoRendaPct != 50.0 {
		t.Fatalf("aporte nao deve inflar comprometimento: esperava 50.0%%, obteve %.1f%%", saude.ComprometimentoRendaPct)
	}
	if saude.TaxaPagueSePrimeiroPct != 20.0 {
		t.Fatalf("esperava taxaPagueSePrimeiroPct=20.0, obteve %.1f", saude.TaxaPagueSePrimeiroPct)
	}
	if saude.Status != "saudavel" {
		t.Fatalf("esperava status=saudavel, obteve %q (%s)", saude.Status, saude.Resumo)
	}
}

func TestCalcularSaudeFinanceira_RiscoComDeficitAbaixoDoSaldoMinimo(t *testing.T) {
	db := novoBancoResumo(t)

	agora := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	saude := calcularSaudeFinanceira(db, contextoSaude{
		Month:               "2026-12",
		SaldoAnteriorLivre:  10000,
		SaldoLivre:          20000,
		SaldoProjetadoLivre: 15000, // abaixo do saldo minimo de 50000
		TotalRendasLivre:    200000,
		TotalDespesasLivre:  195000,
		Expenses: []models.Expense{
			{ID: 1, Descricao: "Despesas", Categoria: "Gastos Avulsos / Compras", ValorTotalCentavos: 195000, MetodoCarteira: "Livre", MesReferencia: "2026-12", Quitada: true},
		},
		Config: models.FinanceConfig{MetaPoupancaPercentual: 20, SaldoMinimoCaixaCentavos: 50000},
	}, agora)

	if saude.Status != "risco" {
		t.Fatalf("esperava status=risco, obteve %q", saude.Status)
	}
	if saude.ExcedenteCaixaCentavos != -35000 || saude.TetoDiarioSeguroCentavos != 0 {
		t.Fatalf("esperava deficit -35000 e teto 0, obteve excedente=%d teto=%d", saude.ExcedenteCaixaCentavos, saude.TetoDiarioSeguroCentavos)
	}
	if len(saude.Sugestoes) == 0 || saude.Sugestoes[0].ID != "deficit-caixa" {
		t.Fatalf("primeira sugestao deveria ser deficit-caixa, veio %+v", saude.Sugestoes)
	}
}
