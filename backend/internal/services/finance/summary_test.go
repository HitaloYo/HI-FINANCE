package finance

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"hi-finance/internal/models"
)

func novoBancoResumo(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	err = db.AutoMigrate(
		&models.Income{},
		&models.Expense{},
		&models.FuturePurchase{},
		&models.GoalDeposit{},
		&models.ExpenseCategory{},
		&models.FinanceConfig{},
		&models.CreditCardInvoice{},
		&models.CreditCardInvoiceItem{},
		&models.StatementImport{},
	)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestGetSummary_CarregaAncoraOFXDoMesAnterior(t *testing.T) {
	db := novoBancoResumo(t)

	saldoNov := int64(62543)
	db.Create(&models.StatementImport{
		Banco: "Nubank", Conta: "732033259", Formato: "ofx", NomeArquivo: "nov.ofx",
		MesReferencia: "2026-11", PeriodoInicio: "2026-11-01", PeriodoFim: "2026-11-30",
		SaldoFinalCentavos: &saldoNov, Status: "aplicado",
	})
	db.Create(&models.Income{
		Descricao: "Salario", ValorCentavos: 208800, Tipo: "Fixa",
		CategoriaCarteira: "Salario", DiaRecebimento: 1, MesReferencia: "2026-12", Recebido: true,
	})
	db.Create(&models.Income{
		Descricao: "Extra previsto", ValorCentavos: 10000, Tipo: "Avulsa",
		CategoriaCarteira: "Extra", DiaRecebimento: 17, MesReferencia: "2026-12", Recebido: false,
	})
	db.Create(&models.Expense{
		Descricao: "Gasto pago", Categoria: "Gastos Avulsos / Compras", Quantidade: 1,
		ValorUnitarioCentavos: 47094, ValorTotalCentavos: 47094, MetodoCarteira: "Livre",
		DataVencimento: "2026-12-08", MesReferencia: "2026-12", Quitada: true,
	})
	db.Create(&models.Expense{
		Descricao: "Conta pendente", Categoria: "Contas Fixas / Recorrentes", Quantidade: 1,
		ValorUnitarioCentavos: 9000, ValorTotalCentavos: 9000, MetodoCarteira: "Livre",
		DataVencimento: "2026-12-15", MesReferencia: "2026-12", Quitada: false,
	})

	res, err := GetSummary(db, "2026-12")
	if err != nil {
		t.Fatal(err)
	}
	if res.SaldoAnteriorLivre != 62543 {
		t.Fatalf("esperava saldoAnteriorLivre=62543, obteve %d", res.SaldoAnteriorLivre)
	}
	if res.ResultadoMesLivre != 161706 {
		t.Fatalf("esperava resultadoMesLivre=161706, obteve %d", res.ResultadoMesLivre)
	}
	if res.SaldoLivre != 224249 {
		t.Fatalf("esperava saldoLivre=224249 (62543+161706), obteve %d", res.SaldoLivre)
	}
	// Projetado: 62543 + (208800 + 10000) - (47094 + 9000) = 225249
	if res.SaldoProjetadoLivre != 225249 {
		t.Fatalf("esperava saldoProjetadoLivre=225249, obteve %d", res.SaldoProjetadoLivre)
	}
	// Sobra mensal (capacidade do mes para metas) continua isolada ao mes: 218800 - 56094 = 162706
	if res.SobraMensalLivre != 162706 {
		t.Fatalf("esperava sobraMensalLivre=162706, obteve %d", res.SobraMensalLivre)
	}
}

func TestGetSummary_CarregaSaldoManualSemOFX(t *testing.T) {
	db := novoBancoResumo(t)

	db.Create(&models.Income{
		Descricao: "Salario Nov", ValorCentavos: 300000, Tipo: "Fixa",
		CategoriaCarteira: "Salario", DiaRecebimento: 5, MesReferencia: "2026-11", Recebido: true,
	})
	db.Create(&models.Income{
		Descricao: "VA Nov", ValorCentavos: 89000, Tipo: "Fixa",
		CategoriaCarteira: "VA", DiaRecebimento: 1, MesReferencia: "2026-11", Recebido: true,
	})
	db.Create(&models.Expense{
		Descricao: "Aluguel Nov", Categoria: "Contas Fixas / Recorrentes", Quantidade: 1,
		ValorUnitarioCentavos: 220000, ValorTotalCentavos: 220000, MetodoCarteira: "Livre",
		DataVencimento: "2026-11-10", MesReferencia: "2026-11", Quitada: true,
	})
	db.Create(&models.Expense{
		Descricao: "Cafe Dez", Categoria: "Alimentação / Mercado", Quantidade: 1,
		ValorUnitarioCentavos: 5000, ValorTotalCentavos: 5000, MetodoCarteira: "Livre",
		DataVencimento: "2026-12-02", MesReferencia: "2026-12", Quitada: true,
	})

	res, err := GetSummary(db, "2026-12")
	if err != nil {
		t.Fatal(err)
	}
	// Saldo anterior manual: 300000 - 220000 = 80000 (VA nao entra na carteira Livre)
	if res.SaldoAnteriorLivre != 80000 {
		t.Fatalf("esperava saldoAnteriorLivre=80000, obteve %d", res.SaldoAnteriorLivre)
	}
	if res.SaldoLivre != 75000 {
		t.Fatalf("esperava saldoLivre=75000, obteve %d", res.SaldoLivre)
	}
}
