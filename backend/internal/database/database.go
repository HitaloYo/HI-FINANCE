package database

import (
	"log"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"hi-finance/internal/models"
)

var DB *gorm.DB

// InitDB inicializa a conexão com o SQLite sem CGO e executa as migrações automáticas.
func InitDB(dbPath string) *gorm.DB {
	if dbPath == "" {
		dbPath = "hi_finance.db"
	}
	migrarBancoLegado(dbPath)

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatalf("Falha crítica ao conectar no SQLite: %v", err)
	}

	// Ativa suporte estrito a chaves estrangeiras no SQLite
	if res := db.Exec("PRAGMA foreign_keys = ON;"); res.Error != nil {
		log.Printf("Aviso: Falha ao ativar PRAGMA foreign_keys: %v", res.Error)
	}

	// AutoMigrate de todos os modelos
	err = db.AutoMigrate(
		&models.Profile{},
		&models.Resume{},
		&models.Education{},
		&models.Experience{},
		&models.Skill{},
		&models.Income{},
		&models.Expense{},
		&models.FuturePurchase{},
		&models.GoalDeposit{},
		&models.CreditCard{},
		&models.CreditCardInvoice{},
		&models.CreditCardInvoiceItem{},
		&models.FinanceConfig{},
		&models.ExpenseCategory{},
		&models.Account{},
		&models.AccountingTransaction{},
		&models.AccountingEntry{},
		&models.ReceiptJob{},
		&models.StatementImport{},
		&models.StatementTransaction{},
		&models.StatementRule{},
	)
	if err != nil {
		log.Fatalf("Falha crítica nas migrações automáticas: %v", err)
	}

	// Seed padrão de contas contábeis básicas (Partidas Dobradas)
	var accCount int64
	db.Model(&models.Account{}).Count(&accCount)
	if accCount == 0 {
		contasPadrao := []models.Account{
			{Codigo: "1.1.01", Nome: "Ativo: Carteira Livre (Conta Corrente)", Tipo: models.AccountTypeAsset},
			{Codigo: "1.1.02", Nome: "Ativo: Carteira VA", Tipo: models.AccountTypeAsset},
			{Codigo: "1.1.03", Nome: "Ativo: Carteira VR", Tipo: models.AccountTypeAsset},
			{Codigo: "1.1.04", Nome: "Ativo: Carteira VT", Tipo: models.AccountTypeAsset},
			{Codigo: "2.1.01", Nome: "Passivo: Faturas de Cartão de Crédito", Tipo: models.AccountTypeLiability},
			{Codigo: "3.1.01", Nome: "Despesa: Alimentação & Mercado", Tipo: models.AccountTypeExpense},
			{Codigo: "3.1.02", Nome: "Despesa: Moradia & Contas Fixas", Tipo: models.AccountTypeExpense},
			{Codigo: "3.1.03", Nome: "Despesa: Transporte & Locomoção", Tipo: models.AccountTypeExpense},
			{Codigo: "3.1.04", Nome: "Despesa: Lazer & Bem-estar", Tipo: models.AccountTypeExpense},
			{Codigo: "3.1.05", Nome: "Despesa: Saúde & Farmácia", Tipo: models.AccountTypeExpense},
		}
		for _, acc := range contasPadrao {
			db.Create(&acc)
		}
	}

	// Seed padrão de configurações financeiras
	var cfgCount int64
	db.Model(&models.FinanceConfig{}).Count(&cfgCount)
	if cfgCount == 0 {
		db.Create(&models.FinanceConfig{AtivaVA: true, AtivaVR: true, AtivaVT: true})
	}

	// Seed padrão de categorias de despesas
	var catCount int64
	db.Model(&models.ExpenseCategory{}).Count(&catCount)
	if catCount == 0 {
		defaultCats := []models.ExpenseCategory{
			{Nome: "Contas Fixas / Recorrentes", CorHex: "#030d4f"},
			{Nome: "Gastos Avulsos / Compras", CorHex: "#ffc52c"},
			{Nome: "Assinaturas Fixas", CorHex: "#820ad1"},
			{Nome: "Alimentação / Mercado", CorHex: "#059669"},
			{Nome: "Transporte / Locomoção", CorHex: "#0284c7"},
			{Nome: "Lazer & Bem-estar", CorHex: "#e85d04"},
			{Nome: "Saúde & Farmácia", CorHex: "#e11d48"},
			{Nome: "Educação & Cursos", CorHex: "#4f46e5"},
		}
		for _, cat := range defaultCats {
			db.Create(&cat)
		}
	}

	DB = db
	return db
}

// migrarBancoLegado renomeia o banco antigo (rh_digital.db, de antes do projeto
// virar Hi-Finance) para o novo nome, preservando os dados já cadastrados.
func migrarBancoLegado(dbPath string) {
	if _, err := os.Stat(dbPath); err == nil {
		return
	}
	legado := filepath.Join(filepath.Dir(dbPath), "rh_digital.db")
	if _, err := os.Stat(legado); err != nil {
		return
	}
	if err := os.Rename(legado, dbPath); err != nil {
		log.Printf("Aviso: não foi possível renomear %s para %s: %v", legado, dbPath, err)
		return
	}
	log.Printf("Banco legado %s migrado para %s", legado, dbPath)
}
