package handlers

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"hi-finance/internal/models"
	"hi-finance/internal/services/eventbus"
	wsService "hi-finance/internal/services/websocket"
)

// ReceiptHandler gerencia upload, status e fluxo em tempo real de talões.
type ReceiptHandler struct {
	db  *gorm.DB
	bus *eventbus.EventBus
	hub *wsService.Hub
}

// NewReceiptHandler cria uma nova instância do handler.
func NewReceiptHandler(db *gorm.DB, bus *eventbus.EventBus, hub *wsService.Hub) *ReceiptHandler {
	return &ReceiptHandler{
		db:  db,
		bus: bus,
		hub: hub,
	}
}

// UploadReceipt recebe o talão, cria o job assíncrono e devolve o job_id em 202 Accepted.
func (h *ReceiptHandler) UploadReceipt(c *fiber.Ctx) error {
	file, err := c.FormFile("receipt")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Arquivo do talão não fornecido no campo 'receipt'",
		})
	}

	// Validação de tamanho (máximo 10MB)
	if file.Size > 10*1024*1024 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Tamanho do talão excede o limite de 10 MB",
		})
	}

	uploadDir := "./uploads/receipts"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Falha ao preparar diretório de uploads de talões",
		})
	}

	jobID := uuid.New().String()
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext == "" {
		ext = ".jpg"
	}
	saveFileName := fmt.Sprintf("%s%s", jobID, ext)
	savePath := filepath.Join(uploadDir, saveFileName)

	if err := c.SaveFile(file, savePath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Falha ao salvar arquivo no disco: %v", err),
		})
	}

	fileURL := fmt.Sprintf("/uploads/receipts/%s", saveFileName)
	job := models.ReceiptJob{
		ID:        jobID,
		FileName:  file.Filename,
		FilePath:  savePath,
		FileURL:   fileURL,
		Status:    models.ReceiptJobStatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := h.db.Create(&job).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Falha ao registrar job no banco: %v", err),
		})
	}

	// Dispara evento EDA para a esteira assíncrona
	h.bus.Publish("receipt:uploaded", jobID)

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"job_id":  jobID,
		"status":  models.ReceiptJobStatusPending,
		"fileUrl": fileURL,
		"message": "Talão recebido com sucesso. Processamento assíncrono em andamento.",
	})
}

// GetJobStatus consulta o estado e itens extraídos de um job.
func (h *ReceiptHandler) GetJobStatus(c *fiber.Ctx) error {
	jobID := c.Params("id")
	var job models.ReceiptJob
	if err := h.db.First(&job, "id = ?", jobID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Job de talão não encontrado",
		})
	}

	return c.JSON(job)
}

// WSHandler atende a conexão do WebSocket e a conecta ao Hub.
func (h *ReceiptHandler) WSHandler() fiber.Handler {
	return websocket.New(func(conn *websocket.Conn) {
		h.hub.RegisterClient(conn)
		defer func() {
			h.hub.UnregisterClient(conn)
			conn.Close()
		}()

		// Mantém a escuta para ping/pong ou fechamento do cliente
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				break
			}
		}
	})
}
