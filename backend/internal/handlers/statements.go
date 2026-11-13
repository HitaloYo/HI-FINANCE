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

const maxArquivosLote = 60

// ImportBatch recebe vários arquivos (campo "arquivos"): extratos e faturas.
// Cada arquivo vai para o mês dele. aplicar=true lança as sugestões dos extratos direto.
func (h *StatementHandler) ImportBatch(c *fiber.Ctx) error {
	form, err := c.MultipartForm()
	if err != nil || len(form.File["arquivos"]) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Envie os arquivos no campo 'arquivos'"})
	}
	files := form.File["arquivos"]
	if len(files) > maxArquivosLote {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Envie no máximo 60 arquivos por vez"})
	}
	arquivos := make([]statement.ArquivoLote, 0, len(files))
	var rejeitados []statement.ResultadoLote
	for _, fh := range files {
		if fh.Size > tamanhoMaxExtrato {
			rejeitados = append(rejeitados, statement.ResultadoLote{Arquivo: fh.Filename, Status: "erro", Mensagem: "Arquivo maior que 5 MB"})
			continue
		}
		f, err := fh.Open()
		if err != nil {
			rejeitados = append(rejeitados, statement.ResultadoLote{Arquivo: fh.Filename, Status: "erro", Mensagem: "Não foi possível ler o arquivo"})
			continue
		}
		dados, err := io.ReadAll(f)
		f.Close()
		if err != nil {
			rejeitados = append(rejeitados, statement.ResultadoLote{Arquivo: fh.Filename, Status: "erro", Mensagem: "Não foi possível ler o arquivo"})
			continue
		}
		arquivos = append(arquivos, statement.ArquivoLote{Nome: fh.Filename, Dados: dados})
	}
	res := statement.ImportarLote(h.db, arquivos, c.FormValue("aplicar") == "true")
	return c.JSON(append(rejeitados, res...))
}

// ListInvoices lista as faturas (sem as compras), com o cartão, para a visão por mês.
func (h *StatementHandler) ListInvoices(c *fiber.Ctx) error {
	q := h.db.Preload("Card").Order("mes_referencia desc, card_id")
	if mes := c.Query("month"); mes != "" {
		q = q.Where("mes_referencia = ?", mes)
	}
	if card := c.Query("card"); card != "" {
		q = q.Where("card_id = ?", card)
	}
	var faturas []models.CreditCardInvoice
	if err := q.Find(&faturas).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao listar faturas"})
	}
	return c.JSON(faturas)
}

// GetInvoice devolve a fatura com as compras.
func (h *StatementHandler) GetInvoice(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}
	var f models.CreditCardInvoice
	if err := h.db.Preload("Card").Preload("Itens", func(db *gorm.DB) *gorm.DB {
		return db.Order("data asc, id asc")
	}).First(&f, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Fatura não encontrada"})
	}
	return c.JSON(f)
}

// UpdateInvoiceItem troca a categoria de uma compra da fatura.
// Com lembrar=true, vale também para as compras iguais e para as próximas faturas.
func (h *StatementHandler) UpdateInvoiceItem(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}
	var body struct {
		Categoria string `json:"categoria"`
		Lembrar   bool   `json:"lembrar"`
	}
	if err := c.BodyParser(&body); err != nil || body.Categoria == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Informe a categoria"})
	}
	var item models.CreditCardInvoiceItem
	if err := h.db.First(&item, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Compra não encontrada"})
	}
	item.Categoria = body.Categoria
	if err := h.db.Save(&item).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao salvar"})
	}
	if body.Lembrar {
		h.db.Model(&models.CreditCardInvoiceItem{}).Where("descricao = ?", item.Descricao).Update("categoria", body.Categoria)
		chave := statement.ChaveRegraCartao(item.Descricao)
		var r models.StatementRule
		h.db.Where("padrao = ?", chave).FirstOrInit(&r, models.StatementRule{Padrao: chave})
		r.Acao, r.Categoria = models.AcaoDespesa, body.Categoria
		h.db.Save(&r)
	}
	return c.JSON(item)
}
