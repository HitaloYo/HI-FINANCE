package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"rh-digital/internal/models"
)

// ListGoalDeposits retorna todos os aportes mensais registrados para uma meta.
func (h *FinanceHandler) ListGoalDeposits(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID de meta inválido"})
	}

	var deposits []models.GoalDeposit
	if err := h.db.Where("future_purchase_id = ?", id).Order("mes_referencia asc").Find(&deposits).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao consultar histórico de aportes"})
	}

	return c.JSON(deposits)
}

// SaveGoalDepositPayload define o schema do payload de registro de aporte.
type SaveGoalDepositPayload struct {
	MesReferencia         string `json:"mesReferencia"`
	MetaSugeridaCentavos  int64  `json:"metaSugeridaCentavos"`
	ValorAportadoCentavos int64  `json:"valorAportadoCentavos"`
}

// SaveGoalDeposit registra ou atualiza o aporte de um mês específico e sincroniza o total reservado da meta.
func (h *FinanceHandler) SaveGoalDeposit(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID de meta inválido"})
	}

	var meta models.FuturePurchase
	if err := h.db.First(&meta, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Meta de planejamento não encontrada"})
	}

	var input SaveGoalDepositPayload
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}

	mes := strings.TrimSpace(input.MesReferencia)
	if mes == "" || len(mes) != 7 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Mês de referência inválido (esperado YYYY-MM)"})
	}

	if input.ValorAportadoCentavos < 0 {
		input.ValorAportadoCentavos = 0
	}
	if input.MetaSugeridaCentavos < 0 {
		input.MetaSugeridaCentavos = 0
	}

	var deposit models.GoalDeposit
	err = h.db.Where("future_purchase_id = ? AND mes_referencia = ?", meta.ID, mes).First(&deposit).Error

	if err != nil {
		// Criar novo aporte
		deposit = models.GoalDeposit{
			FuturePurchaseID:      meta.ID,
			MesReferencia:         mes,
			MetaSugeridaCentavos:  input.MetaSugeridaCentavos,
			ValorAportadoCentavos: input.ValorAportadoCentavos,
		}
		if err := h.db.Create(&deposit).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao criar aporte mensal"})
		}
	} else {
		// Atualizar aporte existente
		deposit.MetaSugeridaCentavos = input.MetaSugeridaCentavos
		deposit.ValorAportadoCentavos = input.ValorAportadoCentavos
		if err := h.db.Save(&deposit).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao atualizar aporte mensal"})
		}
	}

	// Recalcular soma total acumulada para a meta
	var totalAcumulado int64
	row := h.db.Model(&models.GoalDeposit{}).
		Where("future_purchase_id = ?", meta.ID).
		Select("COALESCE(SUM(valor_aportado_centavos), 0)").
		Row()
	_ = row.Scan(&totalAcumulado)

	meta.ValorJaReservadoCentavos = totalAcumulado
	if err := h.db.Model(&meta).Update("valor_ja_reservado_centavos", totalAcumulado).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao sincronizar saldo da meta"})
	}

	return c.JSON(fiber.Map{
		"deposit":                  deposit,
		"valorJaReservadoCentavos": totalAcumulado,
	})
}
