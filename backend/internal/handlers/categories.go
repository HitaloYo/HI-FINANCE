package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"hi-finance/internal/models"
)

// GetConfig retorna as preferências de carteiras e módulos financeiros.
func (h *FinanceHandler) GetConfig(c *fiber.Ctx) error {
	var cfg models.FinanceConfig
	if err := h.db.First(&cfg).Error; err != nil {
		cfg = models.FinanceConfig{AtivaVA: true, AtivaVR: true, AtivaVT: true, MetaPoupancaPercentual: 20}
		_ = h.db.Create(&cfg)
	}
	return c.JSON(cfg)
}

// UpdateConfig atualiza preferências de carteiras e parâmetros de saúde financeira.
func (h *FinanceHandler) UpdateConfig(c *fiber.Ctx) error {
	var cfg models.FinanceConfig
	if err := h.db.First(&cfg).Error; err != nil {
		cfg = models.FinanceConfig{AtivaVA: true, AtivaVR: true, AtivaVT: true, MetaPoupancaPercentual: 20}
		_ = h.db.Create(&cfg)
	}

	var input struct {
		AtivaVA                  *bool  `json:"ativaVA"`
		AtivaVR                  *bool  `json:"ativaVR"`
		AtivaVT                  *bool  `json:"ativaVT"`
		MetaPoupancaPercentual   *int   `json:"metaPoupancaPercentual"`
		SaldoMinimoCaixaCentavos *int64 `json:"saldoMinimoCaixaCentavos"`
	}
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}

	if input.AtivaVA != nil {
		cfg.AtivaVA = *input.AtivaVA
	}
	if input.AtivaVR != nil {
		cfg.AtivaVR = *input.AtivaVR
	}
	if input.AtivaVT != nil {
		cfg.AtivaVT = *input.AtivaVT
	}
	if input.MetaPoupancaPercentual != nil {
		p := *input.MetaPoupancaPercentual
		if p < 0 {
			p = 0
		} else if p > 80 {
			p = 80
		}
		cfg.MetaPoupancaPercentual = p
	}
	if input.SaldoMinimoCaixaCentavos != nil {
		v := *input.SaldoMinimoCaixaCentavos
		if v < 0 {
			v = 0
		}
		cfg.SaldoMinimoCaixaCentavos = v
	}

	if err := h.db.Save(&cfg).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao salvar configurações"})
	}

	return c.JSON(cfg)
}

// ListCategories retorna todas as categorias de despesa cadastradas.
func (h *FinanceHandler) ListCategories(c *fiber.Ctx) error {
	var categories []models.ExpenseCategory
	if err := h.db.Order("nome asc").Find(&categories).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao listar categorias"})
	}
	return c.JSON(categories)
}

// CreateCategory cria uma nova categoria com nome e cor hex.
func (h *FinanceHandler) CreateCategory(c *fiber.Ctx) error {
	var input models.ExpenseCategory
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}

	nome := strings.TrimSpace(input.Nome)
	if nome == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Nome da categoria é obrigatório"})
	}

	cor := strings.TrimSpace(input.CorHex)
	if cor == "" {
		cor = "#030d4f"
	}

	category := models.ExpenseCategory{
		Nome:   nome,
		CorHex: cor,
	}

	if err := h.db.Create(&category).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Categoria com este nome já existe"})
	}

	return c.Status(fiber.StatusCreated).JSON(category)
}

// UpdateCategory atualiza nome e/ou cor de uma categoria existente.
func (h *FinanceHandler) UpdateCategory(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var category models.ExpenseCategory
	if err := h.db.First(&category, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Categoria não encontrada"})
	}

	var input models.ExpenseCategory
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}

	nome := strings.TrimSpace(input.Nome)
	if nome != "" {
		category.Nome = nome
	}
	cor := strings.TrimSpace(input.CorHex)
	if cor != "" {
		category.CorHex = cor
	}

	if err := h.db.Save(&category).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Erro ao atualizar categoria"})
	}

	return c.JSON(category)
}

// DeleteCategory remove uma categoria de despesa.
func (h *FinanceHandler) DeleteCategory(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	if err := h.db.Delete(&models.ExpenseCategory{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao excluir categoria"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
