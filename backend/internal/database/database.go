package database

import (
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"rh-digital/internal/models"
)

var DB *gorm.DB

// InitDB inicializa a conexão com o SQLite sem CGO e executa as migrações automáticas.
func InitDB(dbPath string) *gorm.DB {
	if dbPath == "" {
		dbPath = "rh_digital.db"
	}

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
		&models.Task{},
		&models.FinanceConfig{},
		&models.ExpenseCategory{},
	)
	if err != nil {
		log.Fatalf("Falha crítica nas migrações automáticas: %v", err)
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
