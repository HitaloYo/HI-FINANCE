package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"hi-finance/internal/database"
)

func novoAppIntegracao(t *testing.T) (*fiber.App, *gorm.DB) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "integracao.db")
	db := database.InitDB(dbPath)
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	app := fiber.New()
	finHandler := NewFinanceHandler(db)
	txHandler := NewTransactionHandler(db)
	accHandler := NewAccountHandler(db)

	api := app.Group("/api")
	fin := api.Group("/finance")
	fin.Get("/summary", finHandler.GetSummary)
	fin.Get("/incomes", finHandler.ListIncomes)
	fin.Post("/incomes", finHandler.CreateIncome)
	fin.Get("/expenses", finHandler.ListExpenses)
	fin.Post("/expenses", finHandler.CreateExpense)
	fin.Put("/expenses/:id", finHandler.UpdateExpense)
	fin.Patch("/expenses/:id/toggle-paid", finHandler.ToggleExpensePaid)
	fin.Get("/cards", finHandler.ListCards)
	fin.Post("/cards", finHandler.CreateCard)
	fin.Post("/cards/:id/invoices", finHandler.SaveInvoice)
	fin.Patch("/invoices/:id/toggle-paid", finHandler.ToggleInvoicePaid)

	api.Post("/transactions/batch", txHandler.BatchCreateTransactions)
	api.Get("/accounts/debtors", accHandler.ListDebtors)

	return app, db
}

func requisicaoJSON(t *testing.T, app *fiber.App, method, path string, payload any) (int, []byte) {
	t.Helper()
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("erro ao serializar payload: %v", err)
		}
		body = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, body)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := app.Test(req, 5000)
	if err != nil {
		t.Fatalf("falha na requisicao %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("falha ao ler resposta: %v", err)
	}
	return resp.StatusCode, data
}
