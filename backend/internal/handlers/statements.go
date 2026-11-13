package handlers

import (
	"errors"
	"io"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"hi-finance/internal/models"
	"hi-finance/internal/services/statement"
)

// StatementHandler cuida da importação de extratos bancários (OFX/CSV).
type StatementHandler struct {
	db *gorm.DB
}

func NewStatementHandler(db *gorm.DB) *StatementHandler {
	return &StatementHandler{db: db}
}

const tamanhoMaxExtrato = 5 * 1024 * 1024

// Upload recebe o arquivo no campo "arquivo" e devolve o extrato em revisão.
func (h *StatementHandler) Upload(c *fiber.Ctx) error {
	fh, err := c.FormFile("arquivo")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Envie o arquivo do extrato no campo 'arquivo'"})
	}
	if fh.Size > tamanhoMaxExtrato {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "O extrato passa de 5 MB"})
	}
	f, err := fh.Open()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Não foi possível ler o arquivo"})
	}
	defer f.Close()
	dados, err := io.ReadAll(f)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Não foi possível ler o arquivo"})
	}

	imp, err := statement.Importar(h.db, fh.Filename, dados, c.FormValue("mes"))
	if err != nil {
		status := fiber.StatusBadRequest
		if errors.Is(err, statement.ErrNadaNovo) {
			status = fiber.StatusConflict
		}
		return c.Status(status).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(imp)
}

// List retorna os extratos importados (opcionalmente filtrados por mês).
func (h *StatementHandler) List(c *fiber.Ctx) error {
	q := h.db.Order("periodo_inicio desc, id desc")
	if mes := c.Query("month"); mes != "" {
		q = q.Where("mes_referencia = ?", mes)
	}
	var lista []models.StatementImport
	if err := q.Find(&lista).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao listar extratos"})
	}
	return c.JSON(lista)
}

// Get retorna um extrato com todas as linhas.
func (h *StatementHandler) Get(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}
	var imp models.StatementImport
	err = h.db.Preload("Transacoes", func(db *gorm.DB) *gorm.DB {
		return db.Order("data asc, id asc")
	}).First(&imp, id).Error
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Extrato não encontrado"})
	}
	return c.JSON(imp)
}

// UpdateLine altera ação/categoria/descrição de uma linha em revisão.
func (h *StatementHandler) UpdateLine(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("lineId"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}
	var input statement.AlteracaoLinha
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}
	l, err := statement.AtualizarLinha(h.db, uint(id), input)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(l)
}

// Apply lança no financeiro todas as linhas pendentes do extrato.
func (h *StatementHandler) Apply(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}
	criados, err := statement.Aplicar(h.db, uint(id))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"criados": criados})
}

// Delete desfaz a importação.
func (h *StatementHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}
	if err := statement.Desfazer(h.db, uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao desfazer importação"})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// ListRules lista as regras aprendidas; DeleteRule remove uma.
func (h *StatementHandler) ListRules(c *fiber.Ctx) error {
	var regras []models.StatementRule
	h.db.Order("padrao asc").Find(&regras)
	return c.JSON(regras)
}

func (h *StatementHandler) DeleteRule(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}
	h.db.Delete(&models.StatementRule{}, id)
	return c.SendStatus(fiber.StatusNoContent)
}
