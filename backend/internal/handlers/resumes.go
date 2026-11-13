package handlers

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"hi-finance/internal/models"
	"hi-finance/internal/services/exporter"
)

type ResumeHandler struct {
	db *gorm.DB
}

func NewResumeHandler(db *gorm.DB) *ResumeHandler {
	return &ResumeHandler{db: db}
}

// ListByProfile lista os currículos de um determinado perfil com relações carregadas.
func (h *ResumeHandler) ListByProfile(c *fiber.Ctx) error {
	profileID, err := strconv.Atoi(c.Params("profileId"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID de perfil inválido"})
	}

	var resumes []models.Resume
	err = h.db.Where("profile_id = ?", profileID).
		Preload("Educations").
		Preload("Experiences").
		Preload("Skills").
		Order("id desc").
		Find(&resumes).Error
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao listar currículos"})
	}

	return c.JSON(resumes)
}

// GetResume busca um currículo específico pelo ID com todas as suas coleções.
func (h *ResumeHandler) GetResume(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID de currículo inválido"})
	}

	var resume models.Resume
	err = h.db.Preload("Profile").
		Preload("Educations").
		Preload("Experiences").
		Preload("Skills").
		First(&resume, id).Error
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Currículo não encontrado"})
	}

	return c.JSON(resume)
}

// CreateResume cria um currículo com dados aninhados.
func (h *ResumeHandler) CreateResume(c *fiber.Ctx) error {
	var input models.Resume
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}

	if input.ProfileID == 0 || strings.TrimSpace(input.TituloCurriculo) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ProfileID e TituloCurriculo são obrigatórios"})
	}

	// Verificar se o perfil existe
	var profile models.Profile
	if err := h.db.First(&profile, input.ProfileID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Perfil associado não encontrado"})
	}

	if err := h.db.Create(&input).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Falha ao criar currículo"})
	}

	return c.Status(fiber.StatusCreated).JSON(input)
}

// UpdateResume atualiza transacionalmente o currículo e recria seus itens filhos.
func (h *ResumeHandler) UpdateResume(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var input models.Resume
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}

	var existing models.Resume
	if err := h.db.First(&existing, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Currículo não encontrado"})
	}

	err = h.db.Transaction(func(tx *gorm.DB) error {
		// Atualizar campos principais
		existing.TituloCurriculo = input.TituloCurriculo
		existing.ResumoProfissional = input.ResumoProfissional
		if err := tx.Save(&existing).Error; err != nil {
			return err
		}

		// Remover itens antigos
		if err := tx.Where("resume_id = ?", id).Delete(&models.Education{}).Error; err != nil {
			return err
		}
		if err := tx.Where("resume_id = ?", id).Delete(&models.Experience{}).Error; err != nil {
			return err
		}
		if err := tx.Where("resume_id = ?", id).Delete(&models.Skill{}).Error; err != nil {
			return err
		}

		// Inserir novos itens vinculados ao ID do currículo
		for i := range input.Educations {
			input.Educations[i].ID = 0
			input.Educations[i].ResumeID = existing.ID
		}
		if len(input.Educations) > 0 {
			if err := tx.Create(&input.Educations).Error; err != nil {
				return err
			}
		}

		for i := range input.Experiences {
			input.Experiences[i].ID = 0
			input.Experiences[i].ResumeID = existing.ID
		}
		if len(input.Experiences) > 0 {
			if err := tx.Create(&input.Experiences).Error; err != nil {
				return err
			}
		}

		for i := range input.Skills {
			input.Skills[i].ID = 0
			input.Skills[i].ResumeID = existing.ID
		}
		if len(input.Skills) > 0 {
			if err := tx.Create(&input.Skills).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Falha transacional ao atualizar currículo"})
	}

	return h.GetResume(c)
}

// DeleteResume exclui o currículo e suas relações em cascata.
func (h *ResumeHandler) DeleteResume(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var resume models.Resume
	if err := h.db.First(&resume, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Currículo não encontrado"})
	}

	if err := h.db.Delete(&resume).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao excluir currículo"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// ExportPDF gera e envia o PDF formatado do currículo.
func (h *ResumeHandler) ExportPDF(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var resume models.Resume
	err = h.db.Preload("Profile").
		Preload("Educations").
		Preload("Experiences").
		Preload("Skills").
		First(&resume, id).Error
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Currículo não encontrado"})
	}

	pdfBytes, err := exporter.GenerateResumePDF(&resume, resume.Profile)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fmt.Sprintf("Erro ao gerar PDF: %v", err)})
	}

	nomeClean := sanitizarNomeArquivo(resume.Profile.NomeCompleto)
	tituloClean := sanitizarNomeArquivo(resume.TituloCurriculo)
	filename := fmt.Sprintf("curriculo-%s-%s.pdf", nomeClean, tituloClean)

	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", url.PathEscape(filename)))
	return c.Send(pdfBytes)
}

// ExportDOCX gera e envia o arquivo .docx nativo e editável.
func (h *ResumeHandler) ExportDOCX(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID inválido"})
	}

	var resume models.Resume
	err = h.db.Preload("Profile").
		Preload("Educations").
		Preload("Experiences").
		Preload("Skills").
		First(&resume, id).Error
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Currículo não encontrado"})
	}

	docxBytes, err := exporter.GenerateResumeDOCX(&resume, resume.Profile)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fmt.Sprintf("Erro ao gerar DOCX: %v", err)})
	}

	nomeClean := sanitizarNomeArquivo(resume.Profile.NomeCompleto)
	tituloClean := sanitizarNomeArquivo(resume.TituloCurriculo)
	filename := fmt.Sprintf("curriculo-%s-%s.docx", nomeClean, tituloClean)

	c.Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", url.PathEscape(filename)))
	return c.Send(docxBytes)
}

func sanitizarNomeArquivo(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "-")
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		}
	}
	res := b.String()
	if res == "" {
		return "documento"
	}
	return res
}
