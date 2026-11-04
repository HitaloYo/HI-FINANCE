package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"rh-digital/internal/models"
)

type TaskHandler struct {
	db *gorm.DB
}

func NewTaskHandler(db *gorm.DB) *TaskHandler {
	return &TaskHandler{db: db}
}

// ListTasks lista todas as tarefas ordenadas por status e data.
func (h *TaskHandler) ListTasks(c *fiber.Ctx) error {
	var tasks []models.Task
	if err := h.db.Order("concluida asc, id desc").Find(&tasks).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao listar tarefas"})
	}
	return c.JSON(tasks)
}

// CreateTask adiciona uma nova tarefa rápida.
func (h *TaskHandler) CreateTask(c *fiber.Ctx) error {
	var input models.Task
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}

	input.Titulo = strings.TrimSpace(input.Titulo)
	if input.Titulo == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "O título da tarefa é obrigatório"})
	}

	if err := h.db.Create(&input).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao criar tarefa"})
	}

	return c.Status(fiber.StatusCreated).JSON(input)
}

// ToggleTask alterna o status concluída da tarefa.
func (h *TaskHandler) ToggleTask(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var task models.Task
	if err := h.db.First(&task, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Tarefa não encontrada"})
	}

	task.Concluida = !task.Concluida
	if err := h.db.Save(&task).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao atualizar status da tarefa"})
	}

	return c.JSON(task)
}

// DeleteTask remove uma tarefa.
func (h *TaskHandler) DeleteTask(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	if err := h.db.Delete(&models.Task{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao excluir tarefa"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
