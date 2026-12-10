package handlers

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"hi-finance/internal/models"
	"hi-finance/internal/services/exporter"
	"hi-finance/internal/services/finance"
)

// ListExpenses retorna as despesas filtradas ou gerais.
func (h *FinanceHandler) ListExpenses(c *fiber.Ctx) error {
	mes := c.Query("month")
	query := h.db.Order("data_vencimento asc")
	if mes != "" {
		query = query.Where("mes_referencia = ?", mes)
	}

	var expenses []models.Expense
	if err := query.Find(&expenses).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao listar despesas"})
	}
	return c.JSON(expenses)
}

// CreateExpense cria uma nova despesa calculando ValorTotalCentavos no backend.
func (h *FinanceHandler) CreateExpense(c *fiber.Ctx) error {
	var input models.Expense
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}

	if strings.TrimSpace(input.Descricao) == "" || input.ValorUnitarioCentavos < 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Descrição e valor unitário (>=0) são obrigatórios"})
	}
	if input.Quantidade <= 0 {
		input.Quantidade = 1
	}
	input.ValorTotalCentavos = int64(input.Quantidade) * input.ValorUnitarioCentavos

	if input.MesReferencia == "" {
		if len(input.DataVencimento) >= 7 {
			input.MesReferencia = input.DataVencimento[:7]
		} else {
			input.MesReferencia = time.Now().Format("2006-01")
		}
	}

	if err := h.db.Create(&input).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao registrar despesa"})
	}

	return c.Status(fiber.StatusCreated).JSON(input)
}

// UpdateExpense atualiza uma despesa recalculando o valor total.
func (h *FinanceHandler) UpdateExpense(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var existing models.Expense
	if err := h.db.First(&existing, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Despesa não encontrada"})
	}

	var input models.Expense
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}

	existing.Descricao = input.Descricao
	existing.Categoria = input.Categoria
	existing.Quantidade = input.Quantidade
	if existing.Quantidade <= 0 {
		existing.Quantidade = 1
	}
	existing.ValorUnitarioCentavos = input.ValorUnitarioCentavos
	existing.ValorTotalCentavos = int64(existing.Quantidade) * existing.ValorUnitarioCentavos
	existing.MetodoCarteira = input.MetodoCarteira
	existing.DataVencimento = input.DataVencimento
	if strings.TrimSpace(input.MesReferencia) != "" {
		existing.MesReferencia = input.MesReferencia
	} else if len(existing.DataVencimento) >= 7 {
		existing.MesReferencia = existing.DataVencimento[:7]
	}
	existing.Quitada = input.Quitada
	existing.RecorrenteMensal = input.RecorrenteMensal

	if err := h.db.Save(&existing).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao atualizar despesa"})
	}
	_ = h.db.Model(&models.CreditCardInvoice{}).Where("expense_id = ?", existing.ID).Updates(map[string]any{
		"valor_centavos":  existing.ValorTotalCentavos,
		"data_vencimento": existing.DataVencimento,
		"paga":            existing.Quitada,
	})

	return c.JSON(existing)
}

// DeleteExpense remove uma despesa.
func (h *FinanceHandler) DeleteExpense(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	// Desvincular de faturas de cartão, despesas derivadas e aportes
	_ = h.db.Model(&models.CreditCardInvoice{}).Where("expense_id = ?", id).Update("expense_id", nil)
	_ = h.db.Model(&models.GoalDeposit{}).Where("expense_id = ?", id).Update("expense_id", nil)
	_ = h.db.Model(&models.Expense{}).Where("origem_id = ?", id).Update("origem_id", nil)

	if err := h.db.Delete(&models.Expense{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao excluir despesa"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// ListFuturePurchases retorna o planejamento de compras futuras.
func (h *FinanceHandler) ListFuturePurchases(c *fiber.Ctx) error {
	var list []models.FuturePurchase
	if err := h.db.Order("created_at desc").Find(&list).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao listar compras futuras"})
	}
	return c.JSON(list)
}

// CreateFuturePurchase cria uma nova meta de compra futura.
func (h *FinanceHandler) CreateFuturePurchase(c *fiber.Ctx) error {
	var input models.FuturePurchase
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}

	if strings.TrimSpace(input.ItemDesejado) == "" || input.CustoTotalEstimadoCentavos <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Item desejado e custo estimado (>0) são obrigatórios"})
	}
	if input.Prioridade == "" {
		input.Prioridade = "Media"
	}

	if err := h.db.Create(&input).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao cadastrar compra futura"})
	}

	return c.Status(fiber.StatusCreated).JSON(input)
}

// UpdateFuturePurchase atualiza dados ou valor reservado de uma compra futura.
func (h *FinanceHandler) UpdateFuturePurchase(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var existing models.FuturePurchase
	if err := h.db.First(&existing, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Compra futura não encontrada"})
	}

	var input models.FuturePurchase
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}

	existing.ItemDesejado = input.ItemDesejado
	existing.CustoTotalEstimadoCentavos = input.CustoTotalEstimadoCentavos
	existing.ValorJaReservadoCentavos = input.ValorJaReservadoCentavos
	existing.PrazoDesejado = input.PrazoDesejado
	existing.Prioridade = input.Prioridade

	if err := h.db.Save(&existing).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao atualizar compra futura"})
	}

	return c.JSON(existing)
}

// DeleteFuturePurchase remove a compra futura e suas despesas de aporte geradas.
func (h *FinanceHandler) DeleteFuturePurchase(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var deposits []models.GoalDeposit
	h.db.Where("future_purchase_id = ?", id).Find(&deposits)
	for _, dep := range deposits {
		if dep.ExpenseID != nil {
			h.db.Delete(&models.Expense{}, *dep.ExpenseID)
		}
	}
	h.db.Where("future_purchase_id = ?", id).Delete(&models.GoalDeposit{})

	if err := h.db.Delete(&models.FuturePurchase{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao excluir compra futura"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// ExportFinancePDF gera e transmite o extrato financeiro mensal formatado em PDF.
func (h *FinanceHandler) ExportFinancePDF(c *fiber.Ctx) error {
	mes := c.Query("month")
	if mes == "" {
		mes = time.Now().Format("2006-01")
	}

	summary, err := finance.GetSummary(h.db, mes)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao compilar resumo para PDF"})
	}

	pdfBytes, err := exporter.GenerateFinanceSummaryPDF(summary)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao gerar PDF do extrato"})
	}

	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", fmt.Sprintf("inline; filename=\"extrato-financeiro-%s.pdf\"", mes))
	return c.Send(pdfBytes)
}
