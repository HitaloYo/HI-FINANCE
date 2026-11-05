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
	)
	if err != nil {
		log.Fatalf("Falha crítica nas migrações automáticas: %v", err)
	}

	DB = db
	return db
}
