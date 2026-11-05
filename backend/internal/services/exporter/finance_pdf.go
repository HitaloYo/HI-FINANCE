package exporter

import (
	"bytes"
	"fmt"
	"time"

	"github.com/go-pdf/fpdf"

	"rh-digital/internal/services/finance"
)

// formatCents formata valores em centavos para o padrão brasileiro R$ X.XXX,XX
func formatCents(cents int64) string {
	negativo := false
	if cents < 0 {
		negativo = true
		cents = -cents
	}
	reais := cents / 100
	resto := cents % 100
	strReais := fmt.Sprintf("%d", reais)

	// Adicionar separador de milhar
	n := len(strReais)
	if n > 3 {
		var b bytes.Buffer
		for i, c := range strReais {
			if i > 0 && (n-i)%3 == 0 {
				b.WriteByte('.')
			}
			b.WriteRune(c)
		}
		strReais = b.String()
	}

	prefixo := "R$ "
	if negativo {
		prefixo = "-R$ "
	}
	return fmt.Sprintf("%s%s,%02d", prefixo, strReais, resto)
}

// GenerateFinanceSummaryPDF gera um extrato financeiro mensal formatado em PDF A4.
func GenerateFinanceSummaryPDF(s *finance.SummaryResponse) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(12, 12, 12)
	pdf.SetAutoPageBreak(true, 12)
	pdf.AddPage()

	tr := pdf.UnicodeTranslatorFromDescriptor("")

	// Faixa superior azul marinho (#030d4f)
	pdf.SetFillColor(3, 13, 79)
	pdf.Rect(0, 0, 210, 32, "F")

	// Título do Extrato
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 14)
	pdf.SetXY(12, 8)
	pdf.CellFormat(186, 6, tr("RH - DIGITAL | EXTRATO FINANCEIRO MENSAL"), "", 1, "L", false, 0, "")

	pdf.SetFont("Arial", "", 10)
	pdf.SetXY(12, 16)
	pdf.CellFormat(186, 5, tr(fmt.Sprintf("Mês de Referência: %s  •  Emitido em: %s", s.MesReferencia, time.Now().Format("02/01/2006 15:04"))), "", 1, "L", false, 0, "")

	pdf.SetXY(12, 38)

	// Quadro de Resumo Consolidado (Grid de Saldos)
	pdf.SetFillColor(231, 237, 234) // #e7edea
	pdf.SetTextColor(3, 13, 79)
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(46, 7, tr("Saldo Livre Atual"), "1", 0, "C", true, 0, "")
	pdf.CellFormat(46, 7, tr("Saldo Projetado"), "1", 0, "C", true, 0, "")
	pdf.CellFormat(47, 7, tr("Sobra Mensal"), "1", 0, "C", true, 0, "")
	pdf.CellFormat(47, 7, tr("Total Despesas Mês"), "1", 1, "C", true, 0, "")

	pdf.SetFont("Arial", "B", 11)
	pdf.SetTextColor(0, 0, 0)
	pdf.CellFormat(46, 8, tr(formatCents(s.SaldoLivre)), "1", 0, "C", false, 0, "")
	pdf.CellFormat(46, 8, tr(formatCents(s.SaldoProjetadoLivre)), "1", 0, "C", false, 0, "")

	pdf.SetTextColor(3, 13, 79)
	if s.SobraMensalLivre < 0 {
		pdf.SetTextColor(251, 12, 6) // Vermelho
	}
	pdf.CellFormat(47, 8, tr(formatCents(s.SobraMensalLivre)), "1", 0, "C", false, 0, "")

	pdf.SetTextColor(251, 12, 6)
	pdf.CellFormat(47, 8, tr(formatCents(s.TotalDespesasMes)), "1", 1, "C", false, 0, "")

	// Carteiras Auxiliares (VA, VR, VT)
	pdf.Ln(2)
	pdf.SetFont("Arial", "", 9)
	pdf.SetTextColor(100, 100, 100)
	infoCarteiras := fmt.Sprintf("Benefícios • VA: %s  |  VR: %s  |  VT: %s", formatCents(s.SaldoVA), formatCents(s.SaldoVR), formatCents(s.SaldoVT))
	pdf.CellFormat(186, 5, tr(infoCarteiras), "", 1, "L", false, 0, "")

	pdf.Ln(4)

	// Seção 1: Contas e Despesas do Mês
	pdf.SetFont("Arial", "B", 11)
	pdf.SetTextColor(3, 13, 79)
	pdf.CellFormat(186, 6, tr("1. DESPESAS E CONTAS DO MÊS"), "", 1, "L", false, 0, "")

	// Cabeçalho da Tabela de Despesas
	pdf.SetFont("Arial", "B", 8)
	pdf.SetFillColor(3, 13, 79)
	pdf.SetTextColor(255, 255, 255)
	pdf.CellFormat(66, 6, tr("Descrição"), "1", 0, "L", true, 0, "")
	pdf.CellFormat(24, 6, tr("Tipo"), "1", 0, "C", true, 0, "")
	pdf.CellFormat(22, 6, tr("Carteira"), "1", 0, "C", true, 0, "")
	pdf.CellFormat(24, 6, tr("Vencimento"), "1", 0, "C", true, 0, "")
	pdf.CellFormat(24, 6, tr("Status"), "1", 0, "C", true, 0, "")
	pdf.CellFormat(26, 6, tr("Valor Total"), "1", 1, "R", true, 0, "")

	pdf.SetFont("Arial", "", 8)
	zebra := false
	for _, exp := range s.Despesas {
		if zebra {
			pdf.SetFillColor(245, 247, 246)
		} else {
			pdf.SetFillColor(255, 255, 255)
		}
		zebra = !zebra

		tipo := "Avulsa"
		if exp.RecorrenteMensal || exp.Categoria == "AssinaturaFixa" || exp.Categoria == "ContaMes" {
			tipo = "Fixa"
		}

		status := "Pendente"
		if exp.Quitada {
			status = "Quitada"
		}

		pdf.SetTextColor(40, 40, 40)
		pdf.CellFormat(66, 5.5, tr(exp.Descricao), "1", 0, "L", true, 0, "")
		pdf.CellFormat(24, 5.5, tr(tipo), "1", 0, "C", true, 0, "")
		pdf.CellFormat(22, 5.5, tr(exp.MetodoCarteira), "1", 0, "C", true, 0, "")
		pdf.CellFormat(24, 5.5, tr(exp.DataVencimento), "1", 0, "C", true, 0, "")

		if exp.Quitada {
			pdf.SetTextColor(22, 101, 52) // Verde
		} else {
			pdf.SetTextColor(185, 28, 28) // Vermelho
		}
		pdf.CellFormat(24, 5.5, tr(status), "1", 0, "C", true, 0, "")

		pdf.SetTextColor(0, 0, 0)
		pdf.CellFormat(26, 5.5, tr(formatCents(exp.ValorTotalCentavos)), "1", 1, "R", true, 0, "")
	}

	pdf.Ln(4)

	// Seção 2: Entradas / Rendas do Mês
	pdf.SetFont("Arial", "B", 11)
	pdf.SetTextColor(3, 13, 79)
	pdf.CellFormat(186, 6, tr("2. ENTRADAS E RENDAS DO MÊS"), "", 1, "L", false, 0, "")

	pdf.SetFont("Arial", "B", 8)
	pdf.SetFillColor(3, 13, 79)
	pdf.SetTextColor(255, 255, 255)
	pdf.CellFormat(80, 6, tr("Descrição"), "1", 0, "L", true, 0, "")
	pdf.CellFormat(30, 6, tr("Carteira"), "1", 0, "C", true, 0, "")
	pdf.CellFormat(24, 6, tr("Dia Previsto"), "1", 0, "C", true, 0, "")
	pdf.CellFormat(26, 6, tr("Status"), "1", 0, "C", true, 0, "")
	pdf.CellFormat(26, 6, tr("Valor"), "1", 1, "R", true, 0, "")

	pdf.SetFont("Arial", "", 8)
	zebra = false
	for _, r := range s.Rendas {
		if zebra {
			pdf.SetFillColor(245, 247, 246)
		} else {
			pdf.SetFillColor(255, 255, 255)
		}
		zebra = !zebra

		status := "Pendente"
		if r.RecebidoBool {
			status = "Recebido"
		}

		pdf.SetTextColor(40, 40, 40)
		pdf.CellFormat(80, 5.5, tr(r.Descricao), "1", 0, "L", true, 0, "")
		pdf.CellFormat(30, 5.5, tr(r.CategoriaCarteira), "1", 0, "C", true, 0, "")
		pdf.CellFormat(24, 5.5, tr(fmt.Sprintf("Dia %02d", r.DiaRecebimento)), "1", 0, "C", true, 0, "")

		if r.RecebidoBool {
			pdf.SetTextColor(22, 101, 52)
		} else {
			pdf.SetTextColor(180, 83, 9)
		}
		pdf.CellFormat(26, 5.5, tr(status), "1", 0, "C", true, 0, "")

		pdf.SetTextColor(0, 0, 0)
		pdf.CellFormat(26, 5.5, tr(formatCents(r.Previsto)), "1", 1, "R", true, 0, "")
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
