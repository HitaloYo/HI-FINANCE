package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"hi-finance/internal/models"
)

// AccountHandler disponibiliza a consulta e gestao do plano de contas e devedores.
type AccountHandler struct {
	db *gorm.DB
}

// NewAccountHandler instancia o handler para contas contabeis.
func NewAccountHandler(db *gorm.DB) *AccountHandler {
	return &AccountHandler{db: db}
}

// ListAccounts lista todas as contas contabeis cadastradas.
func (h *AccountHandler) ListAccounts(c *fiber.Ctx) error {
	var accounts []models.Account
	if err := h.db.Where("ativa = ?", true).Order("codigo asc").Find(&accounts).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Falha ao consultar plano de contas: " + err.Error(),
		})
	}
	return c.JSON(accounts)
}

// ListDebtors lista apenas as contas dinamicas de rateio com terceiros (devedores).
func (h *AccountHandler) ListDebtors(c *fiber.Ctx) error {
	var debtors []models.Account
	if err := h.db.Where("tipo = ? AND pessoa_associada != ''", models.AccountTypeAsset).Order("saldo_centavos desc").Find(&debtors).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Falha ao listar devedores: " + err.Error(),
		})
	}
	return c.JSON(debtors)
}

// DebtorInput define o contrato para criacao e atualizacao de devedor.
type DebtorInput struct {
	PessoaAssociada string `json:"pessoaAssociada"`
	SaldoCentavos   int64  `json:"saldoCentavos"`
}

// CreateDebtor cadastra um novo devedor como conta contabil de Ativo.
func (h *AccountHandler) CreateDebtor(c *fiber.Ctx) error {
	var input DebtorInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Payload invalido: " + err.Error(),
		})
	}

	nome := strings.TrimSpace(input.PessoaAssociada)
	if nome == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Nome da pessoa devedora e obrigatorio",
		})
	}

	slug := strings.ToLower(strings.ReplaceAll(nome, " ", "_"))
	codigo := "1.1.05." + slug

	var acc models.Account
	if err := h.db.Where("codigo = ? OR pessoa_associada = ?", codigo, nome).First(&acc).Error; err == nil {
		acc.SaldoCentavos = input.SaldoCentavos
		acc.Ativa = true
		h.db.Save(&acc)
		return c.Status(fiber.StatusOK).JSON(acc)
	}

	acc = models.Account{
		Codigo:          codigo,
		Nome:            "Ativo: Contas a Receber: " + nome,
		Tipo:            models.AccountTypeAsset,
		PessoaAssociada: nome,
		SaldoCentavos:   input.SaldoCentavos,
		Ativa:           true,
	}

	if err := h.db.Create(&acc).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Falha ao criar devedor: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(acc)
}

// UpdateDebtor atualiza o nome e saldo de um devedor existente.
func (h *AccountHandler) UpdateDebtor(c *fiber.Ctx) error {
	id := c.Params("id")
	var acc models.Account
	if err := h.db.First(&acc, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Devedor nao encontrado",
		})
	}

	var input DebtorInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Payload invalido: " + err.Error(),
		})
	}

	nome := strings.TrimSpace(input.PessoaAssociada)
	if nome != "" {
		acc.PessoaAssociada = nome
		acc.Nome = "Ativo: Contas a Receber: " + nome
		slug := strings.ToLower(strings.ReplaceAll(nome, " ", "_"))
		acc.Codigo = "1.1.05." + slug
	}

	acc.SaldoCentavos = input.SaldoCentavos
	acc.Ativa = true

	if err := h.db.Save(&acc).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Falha ao atualizar devedor: " + err.Error(),
		})
	}

	return c.JSON(acc)
}

// DeleteDebtor remove o registro de devedor e suas pernas contabeis vinculadas.
func (h *AccountHandler) DeleteDebtor(c *fiber.Ctx) error {
	id := c.Params("id")
	var acc models.Account
	if err := h.db.First(&acc, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Devedor nao encontrado",
		})
	}

	err := h.db.Transaction(func(tx *gorm.DB) error {
		// Remove pernas contabeis associadas a conta do devedor
		if err := tx.Where("account_id = ?", acc.ID).Delete(&models.AccountingEntry{}).Error; err != nil {
			return err
		}

		// Remove a conta devedora
		if err := tx.Delete(&acc).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Falha ao excluir devedor: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Devedor removido com sucesso",
	})
}
