package handlers

import (
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"hi-finance/internal/models"
	"hi-finance/internal/services/finance"
)

type FinanceHandler struct {
	db *gorm.DB
}

func NewFinanceHandler(db *gorm.DB) *FinanceHandler {
	return &FinanceHandler{db: db}
}

// GetSummary retorna os saldos consolidados, gráficos, compras futuras e transações do mês.
func (h *FinanceHandler) GetSummary(c *fiber.Ctx) error {
	mes := c.Query("month")
	if mes == "" {
		mes = time.Now().Format("2006-01")
	}

	summary, err := finance.GetSummary(h.db, mes)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao compilar resumo financeiro"})
	}

	return c.JSON(summary)
}

// SyncMonth executa a sincronização idempotente de despesas e rendas recorrentes.
func (h *FinanceHandler) SyncMonth(c *fiber.Ctx) error {
	mes := c.Query("month")
	if mes == "" {
		mes = time.Now().Format("2006-01")
	}

	criados, err := finance.SyncMonth(h.db, mes)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"mensagem":        "Sincronização de mês concluída",
		"mesReferencia":   mes,
		"registrosCriados": criados,
	})
}

// ToggleIncomeReceived alterna o status de recebimento de uma renda.
func (h *FinanceHandler) ToggleIncomeReceived(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var income models.Income
	if err := h.db.First(&income, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Renda não encontrada"})
	}

	income.Recebido = !income.Recebido
	if err := h.db.Save(&income).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao atualizar status de renda"})
	}

	return c.JSON(income)
}

// ToggleExpensePaid alterna o status de quitação de uma despesa.
func (h *FinanceHandler) ToggleExpensePaid(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var expense models.Expense
	if err := h.db.First(&expense, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Despesa não encontrada"})
	}

	expense.Quitada = !expense.Quitada
	if err := h.db.Save(&expense).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao atualizar status de quitação"})
	}
	_ = h.db.Model(&models.CreditCardInvoice{}).Where("expense_id = ?", expense.ID).Update("paga", expense.Quitada)

	return c.JSON(expense)
}

// ListIncomes lista rendas filtrando opcionalmente por mês.
func (h *FinanceHandler) ListIncomes(c *fiber.Ctx) error {
	mes := c.Query("month")
	query := h.db.Order("dia_recebimento asc")
	if mes != "" {
		query = query.Where("mes_referencia = ?", mes)
	}

	var incomes []models.Income
	if err := query.Find(&incomes).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao consultar rendas"})
	}
	return c.JSON(incomes)
}

// CreateIncome cadastra uma nova renda.
func (h *FinanceHandler) CreateIncome(c *fiber.Ctx) error {
	var input models.Income
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}

	if strings.TrimSpace(input.Descricao) == "" || input.ValorCentavos < 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Descrição e valor válido (>=0) são obrigatórios"})
	}
	if input.DiaRecebimento < 1 || input.DiaRecebimento > 31 {
		input.DiaRecebimento = 1
	}
	if input.MesReferencia == "" {
		input.MesReferencia = time.Now().Format("2006-01")
	}

	if err := h.db.Create(&input).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Falha ao registrar renda"})
	}

	return c.Status(fiber.StatusCreated).JSON(input)
}

// UpdateIncome atualiza uma renda existente.
func (h *FinanceHandler) UpdateIncome(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var existing models.Income
	if err := h.db.First(&existing, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Renda não encontrada"})
	}

	var input models.Income
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}

	existing.Descricao = input.Descricao
	existing.ValorCentavos = input.ValorCentavos
	existing.Tipo = input.Tipo
	existing.CategoriaCarteira = input.CategoriaCarteira
	existing.DiaRecebimento = input.DiaRecebimento
	if strings.TrimSpace(input.MesReferencia) != "" {
		existing.MesReferencia = input.MesReferencia
	}
	existing.Recebido = input.Recebido

	if err := h.db.Save(&existing).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Falha ao atualizar renda"})
	}

	return c.JSON(existing)
}

// DeleteIncome remove uma renda.
func (h *FinanceHandler) DeleteIncome(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	if err := h.db.Delete(&models.Income{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Falha ao excluir renda"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
