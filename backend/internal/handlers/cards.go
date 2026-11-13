package handlers

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"hi-finance/internal/models"
)

// ListCards retorna a lista de cartões de crédito com suas faturas do mês ou recentes.
func (h *FinanceHandler) ListCards(c *fiber.Ctx) error {
	mes := c.Query("month")
	if mes == "" {
		mes = time.Now().Format("2006-01")
	}

	var cards []models.CreditCard
	if err := h.db.Order("nome asc").Find(&cards).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao listar cartões"})
	}

	// Carregar faturas do mês para cada cartão
	for i := range cards {
		var invoices []models.CreditCardInvoice
		_ = h.db.Where("card_id = ? AND mes_referencia = ?", cards[i].ID, mes).Find(&invoices).Error
		cards[i].Invoices = invoices
	}

	return c.JSON(cards)
}

// CreateCard cadastra um novo cartão de crédito.
func (h *FinanceHandler) CreateCard(c *fiber.Ctx) error {
	var input models.CreditCard
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}

	if strings.TrimSpace(input.Nome) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "O nome do cartão é obrigatório"})
	}
	if input.DiaFechamento < 1 || input.DiaFechamento > 31 {
		input.DiaFechamento = 1
	}
	if input.DiaVencimento < 1 || input.DiaVencimento > 31 {
		input.DiaVencimento = 10
	}
	if input.CorHex == "" {
		input.CorHex = "#030d4f"
	}

	if err := h.db.Create(&input).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao cadastrar cartão"})
	}

	return c.Status(fiber.StatusCreated).JSON(input)
}

// UpdateCard atualiza as informações de um cartão.
func (h *FinanceHandler) UpdateCard(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var card models.CreditCard
	if err := h.db.First(&card, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Cartão não encontrado"})
	}

	var input models.CreditCard
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}

	card.Nome = input.Nome
	card.Bandeira = input.Bandeira
	card.UltimosDigitos = input.UltimosDigitos
	card.LimiteCentavos = input.LimiteCentavos
	card.DiaFechamento = input.DiaFechamento
	card.DiaVencimento = input.DiaVencimento
	if input.CorHex != "" {
		card.CorHex = input.CorHex
	}

	if err := h.db.Save(&card).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao atualizar cartão"})
	}

	return c.JSON(card)
}

// DeleteCard exclui o cartão e suas faturas e despesas vinculadas.
func (h *FinanceHandler) DeleteCard(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var invoices []models.CreditCardInvoice
	_ = h.db.Where("card_id = ?", id).Find(&invoices)
	for _, inv := range invoices {
		if inv.ExpenseID != nil {
			_ = h.db.Delete(&models.Expense{}, *inv.ExpenseID)
		}
		_ = h.db.Where("invoice_id = ?", inv.ID).Delete(&models.CreditCardInvoiceItem{})
	}
	_ = h.db.Where("card_id = ?", id).Delete(&models.CreditCardInvoice{})

	if err := h.db.Delete(&models.CreditCard{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao excluir cartão"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// SaveInvoicePayload schema para lançamento de fatura
type SaveInvoicePayload struct {
	MesReferencia   string `json:"mesReferencia"` // YYYY-MM
	ValorCentavos   int64  `json:"valorCentavos"`
	DataFechamento  string `json:"dataFechamento"` // YYYY-MM-DD
	DataVencimento  string `json:"dataVencimento"` // YYYY-MM-DD
	Paga            bool   `json:"paga"`
	Observacao      string `json:"observacao"`
	SincronizarConta bool  `json:"sincronizarConta"` // Se true, lança/atualiza em Expense
}

// SaveInvoice cria ou atualiza uma fatura e sincroniza opcionalmente com o extrato de despesas.
func (h *FinanceHandler) SaveInvoice(c *fiber.Ctx) error {
	cardID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID de cartão inválido"})
	}

	var card models.CreditCard
	if err := h.db.First(&card, cardID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Cartão não encontrado"})
	}

	var input SaveInvoicePayload
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}

	mes := strings.TrimSpace(input.MesReferencia)
	if mes == "" || len(mes) != 7 {
		mes = time.Now().Format("2006-01")
	}

	// Calcular datas caso não venham explicitamente
	dataFechamento := input.DataFechamento
	if dataFechamento == "" {
		dataFechamento = fmt.Sprintf("%s-%02d", mes, card.DiaFechamento)
	}
	dataVencimento := input.DataVencimento
	if dataVencimento == "" {
		dataVencimento = fmt.Sprintf("%s-%02d", mes, card.DiaVencimento)
	}

	var invoice models.CreditCardInvoice
	err = h.db.Where("card_id = ? AND mes_referencia = ?", card.ID, mes).First(&invoice).Error

	if err != nil {
		invoice = models.CreditCardInvoice{
			CardID:         card.ID,
			MesReferencia:  mes,
			ValorCentavos:  input.ValorCentavos,
			DataFechamento: dataFechamento,
			DataVencimento: dataVencimento,
			Paga:           input.Paga,
			Observacao:     input.Observacao,
		}
		if err := h.db.Create(&invoice).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao criar fatura"})
		}
	} else {
		invoice.ValorCentavos = input.ValorCentavos
		invoice.DataFechamento = dataFechamento
		invoice.DataVencimento = dataVencimento
		invoice.Paga = input.Paga
		invoice.Observacao = input.Observacao
		if err := h.db.Save(&invoice).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao atualizar fatura"})
		}
	}

	// Sincronizar com despesa no extrato se solicitado
	if input.SincronizarConta && input.ValorCentavos > 0 {
		h.syncInvoiceExpense(&card, &invoice)
	}

	return c.JSON(invoice)
}

func (h *FinanceHandler) syncInvoiceExpense(card *models.CreditCard, inv *models.CreditCardInvoice) {
	nomeDespesa := fmt.Sprintf("Fatura %s (%s)", card.Nome, inv.MesReferencia)
	var exp models.Expense

	if inv.ExpenseID != nil {
		if err := h.db.First(&exp, *inv.ExpenseID).Error; err == nil {
			exp.Descricao = nomeDespesa
			exp.ValorUnitarioCentavos = inv.ValorCentavos
			exp.ValorTotalCentavos = inv.ValorCentavos
			exp.DataVencimento = inv.DataVencimento
			exp.MesReferencia = inv.MesReferencia
			exp.Quitada = inv.Paga
			_ = h.db.Save(&exp)
			return
		}
	}

	// Criar nova despesa
	exp = models.Expense{
		Descricao:             nomeDespesa,
		Categoria:             "ContaMes",
		Quantidade:            1,
		ValorUnitarioCentavos: inv.ValorCentavos,
		ValorTotalCentavos:   inv.ValorCentavos,
		MetodoCarteira:        "Livre",
		DataVencimento:        inv.DataVencimento,
		MesReferencia:         inv.MesReferencia,
		Quitada:               inv.Paga,
		RecorrenteMensal:      false,
	}
	if err := h.db.Create(&exp).Error; err == nil {
		inv.ExpenseID = &exp.ID
		_ = h.db.Model(inv).Update("expense_id", exp.ID)
	}
}

// ToggleInvoicePaid alterna o status de paga/pendente de uma fatura.
func (h *FinanceHandler) ToggleInvoicePaid(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var invoice models.CreditCardInvoice
	if err := h.db.First(&invoice, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Fatura não encontrada"})
	}

	invoice.Paga = !invoice.Paga
	if err := h.db.Save(&invoice).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao atualizar fatura"})
	}

	// Sincronizar despesa vinculada se houver
	if invoice.ExpenseID != nil {
		_ = h.db.Model(&models.Expense{}).Where("id = ?", *invoice.ExpenseID).Update("quitada", invoice.Paga)
	}

	return c.JSON(invoice)
}

// DeleteInvoice remove uma fatura e sua despesa vinculada.
func (h *FinanceHandler) DeleteInvoice(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var invoice models.CreditCardInvoice
	if err := h.db.First(&invoice, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Fatura não encontrada"})
	}

	if invoice.ExpenseID != nil {
		_ = h.db.Delete(&models.Expense{}, *invoice.ExpenseID)
	}
	_ = h.db.Where("invoice_id = ?", invoice.ID).Delete(&models.CreditCardInvoiceItem{})

	if err := h.db.Delete(&invoice).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao excluir fatura"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
