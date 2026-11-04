package exporter

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-pdf/fpdf"

	"rh-digital/internal/models"
)

// GenerateResumePDF cria o documento PDF formatado do currículo.
func GenerateResumePDF(resume *models.Resume, profile *models.Profile) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 15)
	pdf.AddPage()

	tr := pdf.UnicodeTranslatorFromDescriptor("")

	// Faixa superior azul escura (#030d4f => R:3, G:13, B:79)
	pdf.SetFillColor(3, 13, 79)
	pdf.Rect(0, 0, 210, 42, "F")

	// Renderizar foto se existir e for acessível no disco
	startX := 15.0
	if profile != nil && profile.FotoURL != "" {
		fotoCaminho := strings.TrimPrefix(profile.FotoURL, "/")
		if _, err := os.Stat(fotoCaminho); err == nil {
			ext := strings.ToUpper(strings.TrimPrefix(filepath.Ext(fotoCaminho), "."))
			if ext == "JPEG" || ext == "JPG" || ext == "PNG" {
				pdf.ImageOptions(fotoCaminho, 15, 6, 30, 30, false, fpdf.ImageOptions{ImageType: ext}, 0, "")
				startX = 50.0
			}
		}
	}

	// Cabeçalho - Nome e Contatos
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 18)
	pdf.SetXY(startX, 10)
	nome := "Profissional"
	if profile != nil && profile.NomeCompleto != "" {
		nome = profile.NomeCompleto
	}
	pdf.CellFormat(195-startX, 8, tr(nome), "", 1, "L", false, 0, "")

	pdf.SetFont("Arial", "", 12)
	pdf.SetX(startX)
	pdf.CellFormat(195-startX, 6, tr(resume.TituloCurriculo), "", 1, "L", false, 0, "")

	// Contatos em linha compacta
	pdf.SetFont("Arial", "", 9)
	pdf.SetX(startX)
	var contatos []string
	if profile != nil {
		if profile.Email != "" {
			contatos = append(contatos, profile.Email)
		}
		if profile.Telefone != "" {
			contatos = append(contatos, profile.Telefone)
		}
		if profile.Cidade != "" {
			contatos = append(contatos, profile.Cidade)
		}
		if profile.LinkedIn != "" {
			contatos = append(contatos, "LinkedIn: "+profile.LinkedIn)
		}
		if profile.GitHub != "" {
			contatos = append(contatos, "GitHub: "+profile.GitHub)
		}
	}
	pdf.CellFormat(195-startX, 5, tr(strings.Join(contatos, " | ")), "", 1, "L", false, 0, "")

	// Posicionar cursor abaixo do cabeçalho
	pdf.SetY(48)
	pdf.SetTextColor(3, 13, 79)

	drawSectionTitle := func(title string) {
		pdf.Ln(4)
		pdf.SetFont("Arial", "B", 13)
		pdf.SetTextColor(3, 13, 79)
		pdf.CellFormat(180, 7, tr(title), "B", 1, "L", false, 0, "")
		pdf.Ln(2)
		pdf.SetTextColor(50, 50, 50)
	}

	// 1. Resumo Profissional
	if strings.TrimSpace(resume.ResumoProfissional) != "" {
		drawSectionTitle("RESUMO PROFISSIONAL")
		pdf.SetFont("Arial", "", 10)
		pdf.MultiCell(180, 5, tr(resume.ResumoProfissional), "", "L", false)
	}

	// 2. Experiências
	if len(resume.Experiences) > 0 {
		drawSectionTitle("EXPERIÊNCIA PROFISSIONAL")
		for _, exp := range resume.Experiences {
			pdf.SetFont("Arial", "B", 11)
			pdf.SetTextColor(3, 13, 79)
			pdf.CellFormat(120, 6, tr(exp.Cargo), "", 0, "L", false, 0, "")

			periodo := exp.DataInicio
			if exp.Atual {
				periodo += " - Atual"
			} else if exp.DataFim != "" {
				periodo += " - " + exp.DataFim
			}
			pdf.SetFont("Arial", "I", 9)
			pdf.SetTextColor(100, 100, 100)
			pdf.CellFormat(60, 6, tr(periodo), "", 1, "R", false, 0, "")

			pdf.SetFont("Arial", "B", 10)
			pdf.SetTextColor(80, 80, 80)
			pdf.CellFormat(180, 5, tr(exp.Empresa), "", 1, "L", false, 0, "")

			if strings.TrimSpace(exp.DescricaoAtividades) != "" {
				pdf.SetFont("Arial", "", 9.5)
				pdf.SetTextColor(40, 40, 40)
				pdf.MultiCell(180, 4.5, tr(exp.DescricaoAtividades), "", "L", false)
			}
			pdf.Ln(2)
		}
	}

	// 3. Formação Acadêmica
	if len(resume.Educations) > 0 {
		drawSectionTitle("FORMAÇÃO ACADÊMICA")
		for _, edu := range resume.Educations {
			pdf.SetFont("Arial", "B", 10.5)
			pdf.SetTextColor(3, 13, 79)
			cursoTxt := fmt.Sprintf("%s (%s)", edu.Curso, edu.Nivel)
			pdf.CellFormat(120, 6, tr(cursoTxt), "", 0, "L", false, 0, "")

			periodo := edu.DataInicio
			if edu.EmAndamento {
				periodo += " - Em andamento"
			} else if edu.DataConclusaoOuPrevisao != "" {
				periodo += " - " + edu.DataConclusaoOuPrevisao
			}
			pdf.SetFont("Arial", "I", 9)
			pdf.SetTextColor(100, 100, 100)
			pdf.CellFormat(60, 6, tr(periodo), "", 1, "R", false, 0, "")

			pdf.SetFont("Arial", "", 10)
			pdf.SetTextColor(70, 70, 70)
			pdf.CellFormat(180, 5, tr(edu.Instituicao), "", 1, "L", false, 0, "")
			pdf.Ln(1.5)
		}
	}

	// 4. Habilidades (Hard e Soft separadas)
	var hardSkills, softSkills []string
	for _, sk := range resume.Skills {
		item := fmt.Sprintf("%s (%s)", sk.Nome, sk.Nivel)
		if sk.Tipo == "SoftSkill" {
			softSkills = append(softSkills, item)
		} else {
			hardSkills = append(hardSkills, item)
		}
	}

	if len(hardSkills) > 0 || len(softSkills) > 0 {
		drawSectionTitle("COMPETÊNCIAS E HABILIDADES")
		if len(hardSkills) > 0 {
			pdf.SetFont("Arial", "B", 10)
			pdf.SetTextColor(3, 13, 79)
			pdf.CellFormat(180, 5, tr("Hard Skills:"), "", 1, "L", false, 0, "")
			pdf.SetFont("Arial", "", 9.5)
			pdf.SetTextColor(40, 40, 40)
			pdf.MultiCell(180, 4.5, tr(strings.Join(hardSkills, " • ")), "", "L", false)
			pdf.Ln(1)
		}
		if len(softSkills) > 0 {
			pdf.SetFont("Arial", "B", 10)
			pdf.SetTextColor(3, 13, 79)
			pdf.CellFormat(180, 5, tr("Soft Skills:"), "", 1, "L", false, 0, "")
			pdf.SetFont("Arial", "", 9.5)
			pdf.SetTextColor(40, 40, 40)
			pdf.MultiCell(180, 4.5, tr(strings.Join(softSkills, " • ")), "", "L", false)
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
