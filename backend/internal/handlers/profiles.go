package handlers

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"rh-digital/internal/models"
)

type ProfileHandler struct {
	db *gorm.DB
}

func NewProfileHandler(db *gorm.DB) *ProfileHandler {
	return &ProfileHandler{db: db}
}

// ListProfiles retorna todos os perfis cadastrados.
func (h *ProfileHandler) ListProfiles(c *fiber.Ctx) error {
	var profiles []models.Profile
	if err := h.db.Order("id desc").Find(&profiles).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao listar perfis"})
	}
	return c.JSON(profiles)
}

// GetProfile busca um perfil pelo ID.
func (h *ProfileHandler) GetProfile(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var profile models.Profile
	if err := h.db.First(&profile, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Perfil não encontrado"})
	}
	return c.JSON(profile)
}

// CreateProfile cria um novo perfil aceitando multipart/form-data.
func (h *ProfileHandler) CreateProfile(c *fiber.Ctx) error {
	nome := strings.TrimSpace(c.FormValue("nomeCompleto"))
	email := strings.TrimSpace(c.FormValue("email"))

	if nome == "" || email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Nome completo e e-mail são obrigatórios"})
	}

	fotoURL, err := salvarFotoUpload(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	profile := models.Profile{
		NomeCompleto: nome,
		Email:        email,
		Telefone:     strings.TrimSpace(c.FormValue("telefone")),
		LinkedIn:     strings.TrimSpace(c.FormValue("linkedIn")),
		GitHub:       strings.TrimSpace(c.FormValue("gitHub")),
		Cidade:       strings.TrimSpace(c.FormValue("cidade")),
		FotoURL:      fotoURL,
	}

	if err := h.db.Create(&profile).Error; err != nil {
		if fotoURL != "" {
			_ = os.Remove(strings.TrimPrefix(fotoURL, "/"))
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao salvar perfil no banco de dados"})
	}

	return c.Status(fiber.StatusCreated).JSON(profile)
}

// UpdateProfile atualiza dados do perfil e foto.
func (h *ProfileHandler) UpdateProfile(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var profile models.Profile
	if err := h.db.First(&profile, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Perfil não encontrado"})
	}

	nome := strings.TrimSpace(c.FormValue("nomeCompleto"))
	email := strings.TrimSpace(c.FormValue("email"))
	if nome != "" {
		profile.NomeCompleto = nome
	}
	if email != "" {
		profile.Email = email
	}
	profile.Telefone = strings.TrimSpace(c.FormValue("telefone"))
	profile.LinkedIn = strings.TrimSpace(c.FormValue("linkedIn"))
	profile.GitHub = strings.TrimSpace(c.FormValue("gitHub"))
	profile.Cidade = strings.TrimSpace(c.FormValue("cidade"))

	// Checar se há nova foto enviada
	novaFotoURL, err := salvarFotoUpload(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if novaFotoURL != "" {
		// Remover foto anterior do disco
		if profile.FotoURL != "" {
			_ = os.Remove(strings.TrimPrefix(profile.FotoURL, "/"))
		}
		profile.FotoURL = novaFotoURL
	}

	if err := h.db.Save(&profile).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao atualizar perfil"})
	}

	return c.JSON(profile)
}

// DeleteProfile exclui o perfil, seus currículos (em cascata) e sua foto.
func (h *ProfileHandler) DeleteProfile(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var profile models.Profile
	if err := h.db.First(&profile, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Perfil não encontrado"})
	}

	fotoParaApagar := profile.FotoURL

	if err := h.db.Delete(&profile).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao excluir perfil"})
	}

	if fotoParaApagar != "" {
		_ = os.Remove(strings.TrimPrefix(fotoParaApagar, "/"))
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// salvarFotoUpload valida e salva no disco o arquivo enviado no form-data "foto".
func salvarFotoUpload(c *fiber.Ctx) (string, error) {
	file, err := c.FormFile("foto")
	if err != nil || file == nil {
		return "", nil // Foto não enviada (opcional)
	}

	// Limite 5 MB
	if file.Size > 5*1024*1024 {
		return "", fmt.Errorf("a imagem excede o tamanho máximo de 5MB")
	}

	// Validação de tipo MIME
	contentType := file.Header.Get("Content-Type")
	extValida := false
	extensao := ""
	switch contentType {
	case "image/jpeg", "image/jpg":
		extValida = true
		extensao = ".jpg"
	case "image/png":
		extValida = true
		extensao = ".png"
	case "image/webp":
		extValida = true
		extensao = ".webp"
	}

	if !extValida {
		// Checar também extensão do nome caso contentType venha genérico
		extLower := strings.ToLower(filepath.Ext(file.Filename))
		if extLower == ".jpg" || extLower == ".jpeg" || extLower == ".png" || extLower == ".webp" {
			extValida = true
			extensao = extLower
		}
	}

	if !extValida {
		return "", fmt.Errorf("formato inválido: apenas JPEG, PNG ou WebP são permitidos")
	}

	uploadDir := filepath.Join("uploads", "avatars")
	_ = os.MkdirAll(uploadDir, 0755)

	novoNome := uuid.New().String() + extensao
	caminhoSalvar := filepath.Join(uploadDir, novoNome)

	if err := c.SaveFile(file, caminhoSalvar); err != nil {
		return "", fmt.Errorf("falha ao salvar arquivo no servidor: %v", err)
	}

	return "/uploads/avatars/" + novoNome, nil
}
