package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"hi-finance/internal/database"
	"hi-finance/internal/handlers"
)

func main() {
	// 1. Conexão com o banco SQLite e migrações
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "hi_finance.db"
	}
	db := database.InitDB(dbPath)

	// 2. Instância do Fiber com configurações de erro
	app := fiber.New(fiber.Config{
		AppName:      "Hi-Finance API v1.0",
		ServerHeader: "Hi-Finance-Fiber",
		BodyLimit:    64 * 1024 * 1024, // importação em lote envia vários arquivos de uma vez
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// 3. Middlewares essenciais
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path}\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:3000, http://127.0.0.1:3000, http://localhost:3001, http://127.0.0.1:3001",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, PATCH, DELETE, OPTIONS",
	}))

	// 4. Arquivos estáticos (Avatares/Uploads)
	app.Static("/uploads", "./uploads")

	// 5. Instanciar Handlers
	profileHandler := handlers.NewProfileHandler(db)
	resumeHandler := handlers.NewResumeHandler(db)
	financeHandler := handlers.NewFinanceHandler(db)
	transactionHandler := handlers.NewTransactionHandler(db)
	accountHandler := handlers.NewAccountHandler(db)
	statementHandler := handlers.NewStatementHandler(db)

	// 6. Registro de Rotas da API
	api := app.Group("/api")

	// Health check
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "Hi-Finance Backend",
			"version": "1.0.0",
		})
	})

	// Rotas do Talent Hub - Profiles
	profiles := api.Group("/profiles")
	profiles.Get("/", profileHandler.ListProfiles)
	profiles.Get("/:id", profileHandler.GetProfile)
	profiles.Post("/", profileHandler.CreateProfile)
	profiles.Put("/:id", profileHandler.UpdateProfile)
	profiles.Delete("/:id", profileHandler.DeleteProfile)

	// Rotas do Talent Hub - Resumes & Exporters
	resumes := api.Group("/resumes")
	resumes.Get("/profile/:profileId", resumeHandler.ListByProfile)
	resumes.Get("/:id", resumeHandler.GetResume)
	resumes.Post("/", resumeHandler.CreateResume)
	resumes.Put("/:id", resumeHandler.UpdateResume)
	resumes.Delete("/:id", resumeHandler.DeleteResume)
	resumes.Get("/:id/export/pdf", resumeHandler.ExportPDF)
	resumes.Get("/:id/export/docx", resumeHandler.ExportDOCX)

	// Rotas do Módulo Financeiro
	fin := api.Group("/finance")
	fin.Get("/summary", financeHandler.GetSummary)
	fin.Get("/export/pdf", financeHandler.ExportFinancePDF)
	fin.Post("/sync-month", financeHandler.SyncMonth)

	// Rendas
	fin.Get("/incomes", financeHandler.ListIncomes)
	fin.Post("/incomes", financeHandler.CreateIncome)
	fin.Put("/incomes/:id", financeHandler.UpdateIncome)
	fin.Delete("/incomes/:id", financeHandler.DeleteIncome)
	fin.Patch("/incomes/:id/toggle-received", financeHandler.ToggleIncomeReceived)

	// Despesas
	fin.Get("/expenses", financeHandler.ListExpenses)
	fin.Post("/expenses", financeHandler.CreateExpense)
	fin.Put("/expenses/:id", financeHandler.UpdateExpense)
	fin.Delete("/expenses/:id", financeHandler.DeleteExpense)
	fin.Patch("/expenses/:id/toggle-paid", financeHandler.ToggleExpensePaid)

	// Compras Futuras e Aportes
	fin.Get("/future-purchases", financeHandler.ListFuturePurchases)
	fin.Post("/future-purchases", financeHandler.CreateFuturePurchase)
	fin.Put("/future-purchases/:id", financeHandler.UpdateFuturePurchase)
	fin.Delete("/future-purchases/:id", financeHandler.DeleteFuturePurchase)
	fin.Get("/future-purchases/:id/deposits", financeHandler.ListGoalDeposits)
	fin.Post("/future-purchases/:id/deposits", financeHandler.SaveGoalDeposit)

	// Cartões e Faturas
	fin.Get("/cards", financeHandler.ListCards)
	fin.Post("/cards", financeHandler.CreateCard)
	fin.Put("/cards/:id", financeHandler.UpdateCard)
	fin.Delete("/cards/:id", financeHandler.DeleteCard)
	fin.Post("/cards/:id/invoices", financeHandler.SaveInvoice)
	fin.Patch("/invoices/:id/toggle-paid", financeHandler.ToggleInvoicePaid)
	fin.Delete("/invoices/:id", financeHandler.DeleteInvoice)

	// Extratos bancários (OFX/CSV)
	fin.Get("/statements", statementHandler.List)
	fin.Post("/statements", statementHandler.Upload)
	fin.Get("/statements/rules", statementHandler.ListRules)
	fin.Delete("/statements/rules/:id", statementHandler.DeleteRule)
	fin.Get("/statements/:id", statementHandler.Get)
	fin.Post("/statements/:id/apply", statementHandler.Apply)
	fin.Delete("/statements/:id", statementHandler.Delete)
	fin.Patch("/statements/lines/:lineId", statementHandler.UpdateLine)

	// Importação em lote (extratos e faturas) e faturas importadas
	fin.Post("/imports", statementHandler.ImportBatch)
	fin.Get("/invoices", statementHandler.ListInvoices)
	fin.Get("/invoices/:id", statementHandler.GetInvoice)
	fin.Patch("/invoice-items/:id", statementHandler.UpdateInvoiceItem)

	// Configurações e Categorias
	fin.Get("/config", financeHandler.GetConfig)
	fin.Put("/config", financeHandler.UpdateConfig)
	fin.Get("/categories", financeHandler.ListCategories)
	fin.Post("/categories", financeHandler.CreateCategory)
	fin.Put("/categories/:id", financeHandler.UpdateCategory)
	fin.Delete("/categories/:id", financeHandler.DeleteCategory)

	// Rotas de Transações Contábeis (Partidas Dobradas & Rateio)
	txs := api.Group("/transactions")
	txs.Post("/batch", transactionHandler.BatchCreateTransactions)

	// Rotas do Plano de Contas e Devedores
	accounts := api.Group("/accounts")
	accounts.Get("/", accountHandler.ListAccounts)
	accounts.Get("/debtors", accountHandler.ListDebtors)
	accounts.Post("/debtors", accountHandler.CreateDebtor)
	accounts.Put("/debtors/:id", accountHandler.UpdateDebtor)
	accounts.Delete("/debtors/:id", accountHandler.DeleteDebtor)

	// 8. Inicialização do servidor na porta configurada (default: 8081 para não colidir com JBoss)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	log.Printf("🚀 Servidor Hi-Finance inicializando na porta %s (http://localhost:%s)", port, port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Erro fatal ao rodar servidor: %v", err)
	}
}
