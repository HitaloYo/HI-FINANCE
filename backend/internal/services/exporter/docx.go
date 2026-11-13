package exporter

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/fumiama/go-docx"

	"hi-finance/internal/models"
)

// GenerateResumeDOCX cria um arquivo .docx nativo e editável para o currículo.
func GenerateResumeDOCX(resume *models.Resume, profile *models.Profile) ([]byte, error) {
	doc := docx.New().WithA4Page().WithDefaultTheme()

	// 1. Título e Identificação do Candidato
	nome := "Profissional"
	if profile != nil && profile.NomeCompleto != "" {
		nome = profile.NomeCompleto
	}

	pHeader := doc.AddParagraph()
	rNome := pHeader.AddText(nome)
	rNome.Bold().Color("030D4F").Size("36") // 18pt

	pCargo := doc.AddParagraph()
	rCargo := pCargo.AddText(resume.TituloCurriculo)
	rCargo.Bold().Color("555555").Size("26") // 13pt

	// 2. Contatos
	if profile != nil {
		var contatos []string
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

		if len(contatos) > 0 {
			pContatos := doc.AddParagraph()
			rContatos := pContatos.AddText(strings.Join(contatos, "  |  "))
			rContatos.Color("666666").Size("20") // 10pt
		}
	}

	doc.AddParagraph() // Espaçador

	addSecao := func(titulo string) {
		p := doc.AddParagraph()
		r := p.AddText(titulo)
		r.Bold().Color("030D4F").Size("24").Underline("single") // 12pt
	}

	// 3. Resumo Profissional
	if strings.TrimSpace(resume.ResumoProfissional) != "" {
		addSecao("RESUMO PROFISSIONAL")
		pResumo := doc.AddParagraph()
		rResumo := pResumo.AddText(resume.ResumoProfissional)
		rResumo.Color("333333").Size("21")
		doc.AddParagraph()
	}

	// 4. Experiência Profissional
	if len(resume.Experiences) > 0 {
		addSecao("EXPERIÊNCIA PROFISSIONAL")
		for _, exp := range resume.Experiences {
			pItem := doc.AddParagraph()
			rCargoItem := pItem.AddText(exp.Cargo)
			rCargoItem.Bold().Color("030D4F").Size("22")

			periodo := "  (" + exp.DataInicio
			if exp.Atual {
				periodo += " - Atual)"
			} else if exp.DataFim != "" {
				periodo += " - " + exp.DataFim + ")"
			} else {
				periodo += ")"
			}
			rPeriodo := pItem.AddText(periodo)
			rPeriodo.Italic().Color("777777").Size("20")

			pEmpresa := doc.AddParagraph()
			rEmpresa := pEmpresa.AddText(exp.Empresa)
			rEmpresa.Bold().Color("555555").Size("20")

			if strings.TrimSpace(exp.DescricaoAtividades) != "" {
				pDesc := doc.AddParagraph()
				rDesc := pDesc.AddText(exp.DescricaoAtividades)
				rDesc.Color("333333").Size("20")
			}
			doc.AddParagraph()
		}
	}

	// 5. Formação Acadêmica
	if len(resume.Educations) > 0 {
		addSecao("FORMAÇÃO ACADÊMICA")
		for _, edu := range resume.Educations {
			pItem := doc.AddParagraph()
			cursoTexto := fmt.Sprintf("%s (%s)", edu.Curso, edu.Nivel)
			rCurso := pItem.AddText(cursoTexto)
			rCurso.Bold().Color("030D4F").Size("22")

			periodo := "  (" + edu.DataInicio
			if edu.EmAndamento {
				periodo += " - Em andamento)"
			} else if edu.DataConclusaoOuPrevisao != "" {
				periodo += " - " + edu.DataConclusaoOuPrevisao + ")"
			} else {
				periodo += ")"
			}
			rPeriodo := pItem.AddText(periodo)
			rPeriodo.Italic().Color("777777").Size("20")

			pInst := doc.AddParagraph()
			rInst := pInst.AddText(edu.Instituicao)
			rInst.Color("555555").Size("20")
			doc.AddParagraph()
		}
	}

	// 6. Habilidades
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
		addSecao("COMPETÊNCIAS E HABILIDADES")
		if len(hardSkills) > 0 {
			pHard := doc.AddParagraph()
			rTitle := pHard.AddText("Hard Skills: ")
			rTitle.Bold().Color("030D4F").Size("21")
			rHard := pHard.AddText(strings.Join(hardSkills, " • "))
			rHard.Color("333333").Size("20")
		}
		if len(softSkills) > 0 {
			pSoft := doc.AddParagraph()
			rTitle := pSoft.AddText("Soft Skills: ")
			rTitle.Bold().Color("030D4F").Size("21")
			rSoft := pSoft.AddText(strings.Join(softSkills, " • "))
			rSoft.Color("333333").Size("20")
		}
	}

	var buf bytes.Buffer
	if _, err := doc.WriteTo(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
