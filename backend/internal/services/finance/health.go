package finance

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"hi-finance/internal/models"
)

type contextoSaude struct {
	Month               string
	SaldoAnteriorLivre  int64
	SaldoLivre          int64
	SaldoProjetadoLivre int64
	SaldoVA             int64
	SaldoVT             int64
	TotalRendasLivre    int64
	TotalDespesasLivre  int64
	TotalReservado      int64
	Incomes             []models.Income
	Expenses            []models.Expense
	GastosPorCategoria  []CategoriaGasto
	Config              models.FinanceConfig
}

// calcularSaudeFinanceira consolida indicadores baseados em Gitman (Cap. 2 e 3) e Kiyosaki (Cap. 2, 3 e 8).
func calcularSaudeFinanceira(db *gorm.DB, ctx contextoSaude, agora time.Time) *SaudeFinanceira {
	metaPct := ctx.Config.MetaPoupancaPercentual
	if metaPct < 0 || metaPct > 80 {
		metaPct = 20
	}

	// Aportes em metas/reservas do mês (Kiyosaki Cap. 8: "Pague-se em primeiro lugar").
	var depositos []models.GoalDeposit
	db.Where("mes_referencia = ?", ctx.Month).Find(&depositos)
	var aportadoMes int64
	despesasAporte := map[uint]bool{}
	for _, d := range depositos {
		aportadoMes += d.ValorAportadoCentavos
		if d.ExpenseID != nil {
			despesasAporte[*d.ExpenseID] = true
		}
	}

	media3Meses, mediaCat3Meses := historicoDespesas3Meses(db, ctx.Month)
	baseCustoMensal := media3Meses
	if baseCustoMensal <= 0 {
		baseCustoMensal = ctx.TotalDespesasLivre - aportadoMes
		if baseCustoMensal < 0 {
			baseCustoMensal = 0
		}
	}

	// Calendário do mês
	diasNoMes, diasDecorridos, diasRestantes, pctMes := calcularCalendarioMes(ctx.Month, agora)

	// Orçamento de Caixa (Gitman Cap. 3 - Tabela 3.7)
	saldoMinimo := ctx.Config.SaldoMinimoCaixaCentavos
	saldoMinimoAuto := false
	if saldoMinimo <= 0 {
		saldoMinimoAuto = true
		piso := int64(math.Round(float64(baseCustoMensal) * 0.25))
		if piso < 50000 {
			piso = 50000 // mínimo operacional R$ 500,00
		}
		saldoMinimo = piso
	}
	excedenteCaixa := ctx.SaldoProjetadoLivre - saldoMinimo

	metaAporteMes := int64(math.Round(float64(ctx.TotalRendasLivre) * float64(metaPct) / 100.0))
	faltaAportar := metaAporteMes - aportadoMes
	if faltaAportar < 0 {
		faltaAportar = 0
	}
	livreParaGastar := excedenteCaixa - faltaAportar
	var tetoDiario, tetoSemanal int64
	if livreParaGastar > 0 && diasRestantes > 0 {
		tetoDiario = livreParaGastar / int64(diasRestantes)
		diasSemana := diasRestantes
		if diasSemana > 7 {
			diasSemana = 7
		}
		tetoSemanal = tetoDiario * int64(diasSemana)
	}

	// Consumo efetivo (exclui aportes para a coluna de ativos) e passivos/obrigações fixas
	var consumoLivre, passivosFixos, contasPendentesLivre, rendasPendentesLivre int64
	var gastoAlimLivre, gastoTranspLivre int64
	for _, exp := range ctx.Expenses {
		if exp.MetodoCarteira != "Livre" {
			continue
		}
		if !exp.Quitada {
			contasPendentesLivre += exp.ValorTotalCentavos
		}
		if despesasAporte[exp.ID] {
			continue
		}
		consumoLivre += exp.ValorTotalCentavos
		if ehPassivoOuFixa(exp) {
			passivosFixos += exp.ValorTotalCentavos
		}
		catLower := strings.ToLower(exp.Categoria)
		descLower := strings.ToLower(exp.Descricao)
		if strings.Contains(catLower, "alimenta") || strings.Contains(descLower, "ifood") || strings.Contains(descLower, "lanche") || strings.Contains(descLower, "marlucia") || strings.Contains(descLower, "paodahora") {
			gastoAlimLivre += exp.ValorTotalCentavos
		}
		if strings.Contains(catLower, "transporte") || strings.Contains(descLower, "uber") || strings.Contains(descLower, "99 ") {
			gastoTranspLivre += exp.ValorTotalCentavos
		}
	}
	for _, inc := range ctx.Incomes {
		if (inc.CategoriaCarteira == "Salario" || inc.CategoriaCarteira == "Extra" || inc.CategoriaCarteira == "") && !inc.Recebido {
			rendasPendentesLivre += inc.ValorCentavos
		}
	}

	// Índices de Gitman (Cap. 2: Liquidez, Margem Líquida, Tamanho Comum, Série Temporal)
	var compromPct, margemPct, passivosPct, taxaPagueSePct float64
	if ctx.TotalRendasLivre > 0 {
		compromPct = arred1(float64(consumoLivre) / float64(ctx.TotalRendasLivre) * 100)
		margemPct = arred1(float64(ctx.TotalRendasLivre-consumoLivre) / float64(ctx.TotalRendasLivre) * 100)
		passivosPct = arred1(float64(passivosFixos) / float64(ctx.TotalRendasLivre) * 100)
		taxaPagueSePct = arred1(float64(aportadoMes) / float64(ctx.TotalRendasLivre) * 100)
	}

	var liquidez float64
	baseLiquidez := "ciclo"
	if contasPendentesLivre > 0 {
		baseLiquidez = "pendentes"
		disponivel := ctx.SaldoLivre + rendasPendentesLivre
		if disponivel > 0 {
			liquidez = arred2(float64(disponivel) / float64(contasPendentesLivre))
		}
	} else if ctx.TotalDespesasLivre > 0 {
		disponivelCiclo := ctx.SaldoAnteriorLivre + ctx.TotalRendasLivre
		if disponivelCiclo > 0 {
			liquidez = arred2(float64(disponivelCiclo) / float64(ctx.TotalDespesasLivre))
		}
	} else if ctx.SaldoLivre > 0 || ctx.TotalRendasLivre > 0 {
		liquidez = 2.0
	}

	var desvioMediaPct float64
	if media3Meses > 0 {
		desvioMediaPct = arred1(float64(consumoLivre-media3Meses) / float64(media3Meses) * 100)
	}

	// Sobrevivência em meses/dias (Kiyosaki Cap. 2 - definição de Buckminster Fuller)
	ativosLiquidos := ctx.TotalReservado
	if ctx.SaldoLivre > 0 {
		ativosLiquidos += ctx.SaldoLivre
	}
	var mesesSobrev float64
	var diasSobrev int
	if baseCustoMensal > 0 {
		mesesSobrev = arred2(float64(ativosLiquidos) / float64(baseCustoMensal))
		diasSobrev = int(math.Round(mesesSobrev * 30))
	}

	// Demonstração de Tamanho Comum (Gitman Cap. 2.6)
	composicao := montarComposicaoRenda(ctx.GastosPorCategoria, ctx.TotalRendasLivre, mediaCat3Meses)

	saude := &SaudeFinanceira{
		RecebimentosLivreCentavos: ctx.TotalRendasLivre,
		DesembolsosLivreCentavos:  ctx.TotalDespesasLivre,
		FluxoCaixaLiquidoCentavos: ctx.TotalRendasLivre - ctx.TotalDespesasLivre,
		SaldoMinimoCaixaCentavos:  saldoMinimo,
		SaldoMinimoAutomatico:     saldoMinimoAuto,
		ExcedenteCaixaCentavos:    excedenteCaixa,
		MetaPoupancaPercentual:    metaPct,
		MetaAporteMesCentavos:     metaAporteMes,
		AportadoMesCentavos:       aportadoMes,
		TaxaPagueSePrimeiroPct:    taxaPagueSePct,
		LivreParaGastarCentavos:   livreParaGastar,
		TetoDiarioSeguroCentavos:  tetoDiario,
		TetoSemanalSeguroCentavos: tetoSemanal,
		DiasNoMes:                 diasNoMes,
		DiasDecorridos:            diasDecorridos,
		DiasRestantes:             diasRestantes,
		PercentualMesDecorrido:    pctMes,
		ComprometimentoRendaPct:   compromPct,
		MargemLiquidaPct:          margemPct,
		LiquidezCorrente:          liquidez,
		BaseLiquidez:              baseLiquidez,
		PesoPassivosFixosPct:      passivosPct,
		PassivosFixosCentavos:     passivosFixos,
		MediaDespesas3Meses:       baseCustoMensal,
		DesvioGastoVsMediaPct:     desvioMediaPct,
		MesesSobrevivencia:        mesesSobrev,
		DiasSobrevivencia:         diasSobrev,
		ComposicaoRenda:           composicao,
	}

	saude.Status, saude.Resumo = classificarSaude(saude)
	saude.Sugestoes = gerarSugestoesSaude(saude, ctx, ativosLiquidos, gastoAlimLivre, gastoTranspLivre)
	return saude
}

func classificarSaude(s *SaudeFinanceira) (string, string) {
	if s.RecebimentosLivreCentavos == 0 && s.DesembolsosLivreCentavos == 0 {
		return "atencao", "Sem movimentações suficientes neste mês para avaliar o fluxo de caixa."
	}
	if s.ExcedenteCaixaCentavos < 0 || (s.LiquidezCorrente > 0 && s.LiquidezCorrente < 1.0) || s.ComprometimentoRendaPct > 85 {
		return "risco", "Caixa pressionado: despesas ou compromissos estão comprimindo seu saldo mínimo de segurança."
	}
	if s.ComprometimentoRendaPct > 70 || s.MesesSobrevivencia < 3.0 || s.PesoPassivosFixosPct > 35 || s.LivreParaGastarCentavos < 0 {
		return "atencao", "Fluxo positivo, mas exige disciplina nos próximos dias para preservar reserva e cumprir sua meta."
	}
	return "saudavel", "Liquidez confortável, gastos controlados e excedente disponível para fortalecer sua coluna de ativos."
}

func gerarSugestoesSaude(s *SaudeFinanceira, ctx contextoSaude, ativosLiquidos, gastoAlimLivre, gastoTranspLivre int64) []SugestaoSaude {
	lista := make([]SugestaoSaude, 0, 6)

	if s.ExcedenteCaixaCentavos < 0 {
		lista = append(lista, SugestaoSaude{
			ID:         "deficit-caixa",
			Prioridade: "alta",
			Titulo:     "Orçamento abaixo do saldo mínimo de caixa",
			Descricao:  fmt.Sprintf("A previsão de fim de mês está %s abaixo do colchão mínimo (%s). Corte despesas variáveis antes de assumir novas saídas.", fmtBRL(-s.ExcedenteCaixaCentavos), fmtBRL(s.SaldoMinimoCaixaCentavos)),
			Fonte:      "Gitman, Cap. 3 (Orçamento de Caixa - Tabela 3.7)",
			AcaoLabel:  "Revisar lançamentos",
			AcaoRota:   "/financeiro/lancamentos",
		})
	}

	if s.MediaDespesas3Meses > 0 && s.MesesSobrevivencia < 3.0 {
		meta3Meses := s.MediaDespesas3Meses * 3
		falta := meta3Meses - ativosLiquidos
		if falta > 0 {
			prio := "media"
			if s.MesesSobrevivencia < 1.0 {
				prio = "alta"
			}
			lista = append(lista, SugestaoSaude{
				ID:         "reserva-sobrevivencia",
				Prioridade: prio,
				Titulo:     fmt.Sprintf("Sobrevivência atual de %.1f mês (%d dias)", s.MesesSobrevivencia, s.DiasSobrevivencia),
				Descricao:  fmt.Sprintf("Seu caixa e reservas cobrem %.1f mês do seu custo médio (%s/mês). Faltam %s para atingir 3 meses de proteção.", s.MesesSobrevivencia, fmtBRL(s.MediaDespesas3Meses), fmtBRL(falta)),
				Fonte:      "Kiyosaki, Cap. 2 (Sobrevivência) e Gitman, Cap. 3 (Metas)",
				AcaoLabel:  "Planejar reserva",
				AcaoRota:   "/financeiro/metas",
			})
		}
	}

	if s.MetaAporteMesCentavos > 0 && s.AportadoMesCentavos < s.MetaAporteMesCentavos && s.ExcedenteCaixaCentavos > 0 {
		faltaAporte := s.MetaAporteMesCentavos - s.AportadoMesCentavos
		sugerido := faltaAporte
		if sugerido > s.ExcedenteCaixaCentavos {
			sugerido = s.ExcedenteCaixaCentavos
		}
		lista = append(lista, SugestaoSaude{
			ID:         "pague-se-primeiro",
			Prioridade: "media",
			Titulo:     fmt.Sprintf("Pague-se primeiro: separe %s neste mês", fmtBRL(sugerido)),
			Descricao:  fmt.Sprintf("Sua meta de %d%% da renda pede %s/mês para a coluna de ativos e você aportou %s até agora. Separar antes de gastar evita consumir o excedente.", s.MetaPoupancaPercentual, fmtBRL(s.MetaAporteMesCentavos), fmtBRL(s.AportadoMesCentavos)),
			Fonte:      "Kiyosaki, Cap. 8 (Passo 7 - Autodisciplina)",
			AcaoLabel:  "Registrar aporte",
			AcaoRota:   "/financeiro/metas",
		})
	}

	if ctx.Config.AtivaVA && ctx.SaldoVA > 10000 && gastoAlimLivre >= 10000 {
		lista = append(lista, SugestaoSaude{
			ID:         "vazamento-va",
			Prioridade: "media",
			Titulo:     "Alimentação saindo da conta com VA disponível",
			Descricao:  fmt.Sprintf("Você gastou %s com alimentação/lanches na conta corrente enquanto o Vale-alimentação tem %s disponíveis. Migrar parte disso libera caixa direto para sua reserva.", fmtBRL(gastoAlimLivre), fmtBRL(ctx.SaldoVA)),
			Fonte:      "Gitman, Cap. 2 (Tamanho Comum) e Cap. 3 (Fluxo de Caixa)",
			AcaoLabel:  "Ver gastos",
			AcaoRota:   "/financeiro/lancamentos",
		})
	}

	if ctx.Config.AtivaVT && ctx.SaldoVT > 10000 && gastoTranspLivre >= 10000 {
		lista = append(lista, SugestaoSaude{
			ID:         "vazamento-vt",
			Prioridade: "media",
			Titulo:     "Transporte saindo da conta com VT disponível",
			Descricao:  fmt.Sprintf("Foram %s em corridas/transporte na conta corrente com %s disponíveis no Vale-transporte. Reduzir esse vazamento protege seu teto diário.", fmtBRL(gastoTranspLivre), fmtBRL(ctx.SaldoVT)),
			Fonte:      "Gitman, Cap. 2 (Tamanho Comum) e Cap. 3 (Fluxo de Caixa)",
			AcaoLabel:  "Ver gastos",
			AcaoRota:   "/financeiro/lancamentos",
		})
	}

	if s.PesoPassivosFixosPct > 35 {
		lista = append(lista, SugestaoSaude{
			ID:         "passivos-fixos",
			Prioridade: "alta",
			Titulo:     fmt.Sprintf("Faturas e compromissos fixos em %.0f%% da renda", s.PesoPassivosFixosPct),
			Descricao:  fmt.Sprintf("Cartão, parcelas e contas fixas somam %s. Evite novas parcelas até trazer esse peso para baixo de 35%% da renda.", fmtBRL(s.PassivosFixosCentavos)),
			Fonte:      "Kiyosaki, Cap. 2 (Passivos) e Gitman, Cap. 2.5 (Cobertura Fixa)",
			AcaoLabel:  "Ver cartões",
			AcaoRota:   "/financeiro/cartoes",
		})
	}

	if s.DiasRestantes > 0 && s.ComprometimentoRendaPct > s.PercentualMesDecorrido+20 && s.ComprometimentoRendaPct > 50 {
		lista = append(lista, SugestaoSaude{
			ID:         "ritmo-acelerado",
			Prioridade: "media",
			Titulo:     fmt.Sprintf("Ritmo de gasto acima do calendário (%.0f%% no dia %d)", s.ComprometimentoRendaPct, s.DiasDecorridos),
			Descricao:  fmt.Sprintf("Você já comprometeu %.0f%% da renda com %.0f%% do mês corrido. Mantenha gastos variáveis dentro de %s/dia nos próximos %d dias.", s.ComprometimentoRendaPct, s.PercentualMesDecorrido, fmtBRL(s.TetoDiarioSeguroCentavos), s.DiasRestantes),
			Fonte:      "Gitman, Cap. 3 (Controle Orçamentário de Curto Prazo)",
		})
	}

	if s.ExcedenteCaixaCentavos > 0 && s.MargemLiquidaPct >= float64(s.MetaPoupancaPercentual) && len(lista) < 5 {
		lista = append(lista, SugestaoSaude{
			ID:         "excedente-investivel",
			Prioridade: "positiva",
			Titulo:     fmt.Sprintf("Excedente de caixa de %s disponível", fmtBRL(s.ExcedenteCaixaCentavos)),
			Descricao:  fmt.Sprintf("Sua margem líquida está em %.1f%%. Acima do saldo mínimo (%s), esse excedente pode ser direcionado para ativos líquidos geradores de juros compostos.", s.MargemLiquidaPct, fmtBRL(s.SaldoMinimoCaixaCentavos)),
			Fonte:      "Gitman, Cap. 3 e Cap. 4 (Excedente e Juros Compostos) + Kiyosaki, Cap. 3",
			AcaoLabel:  "Abrir metas",
			AcaoRota:   "/financeiro/metas",
		})
	}

	if len(lista) > 5 {
		lista = lista[:5]
	}
	return lista
}

func montarComposicaoRenda(gastos []CategoriaGasto, rendasLivre int64, mediaCat3Meses map[string]int64) []CategoriaTamanhoComum {
	res := make([]CategoriaTamanhoComum, 0, len(gastos))
	for _, g := range gastos {
		livre := g.Carteiras["Livre"]
		if livre <= 0 {
			continue
		}
		var pctRenda, variacao float64
		if rendasLivre > 0 {
			pctRenda = arred1(float64(livre) / float64(rendasLivre) * 100)
		}
		mediaAnt := mediaCat3Meses[g.Categoria]
		if mediaAnt > 0 {
			variacao = arred1(float64(livre-mediaAnt) / float64(mediaAnt) * 100)
		}
		res = append(res, CategoriaTamanhoComum{
			Categoria:            g.Categoria,
			CorHex:               g.CorHex,
			TotalCentavos:        livre,
			PercentualRenda:      pctRenda,
			MediaAnteriorCentavo: mediaAnt,
			VariacaoVsMediaPct:   variacao,
		})
	}
	sort.Slice(res, func(i, j int) bool { return res[i].TotalCentavos > res[j].TotalCentavos })
	if len(res) > 6 {
		res = res[:6]
	}
	return res
}

func historicoDespesas3Meses(db *gorm.DB, month string) (int64, map[string]int64) {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return 0, map[string]int64{}
	}
	meses := []string{
		t.AddDate(0, -1, 0).Format("2006-01"),
		t.AddDate(0, -2, 0).Format("2006-01"),
		t.AddDate(0, -3, 0).Format("2006-01"),
	}
	var exps []models.Expense
	db.Where("mes_referencia IN ? AND metodo_carteira = ?", meses, "Livre").Find(&exps)
	if len(exps) == 0 {
		return 0, map[string]int64{}
	}
	porMes := map[string]int64{}
	porCat := map[string]int64{}
	for _, e := range exps {
		porMes[e.MesReferencia] += e.ValorTotalCentavos
		porCat[e.Categoria] += e.ValorTotalCentavos
	}
	qtdMeses := int64(len(porMes))
	var soma int64
	for _, v := range porMes {
		soma += v
	}
	mediasCat := make(map[string]int64, len(porCat))
	for k, v := range porCat {
		mediasCat[k] = v / qtdMeses
	}
	return soma / qtdMeses, mediasCat
}

func calcularCalendarioMes(month string, agora time.Time) (diasNoMes, decorridos, restantes int, pct float64) {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return 30, 15, 15, 50
	}
	diasNoMes = time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	mesAtual := agora.Format("2006-01")
	switch {
	case month < mesAtual:
		decorridos, restantes = diasNoMes, 0
	case month > mesAtual:
		decorridos, restantes = 0, diasNoMes
	default:
		decorridos = agora.Day()
		if decorridos > diasNoMes {
			decorridos = diasNoMes
		}
		restantes = diasNoMes - decorridos
	}
	pct = arred1(float64(decorridos) / float64(diasNoMes) * 100)
	return diasNoMes, decorridos, restantes, pct
}

func ehPassivoOuFixa(e models.Expense) bool {
	if e.RecorrenteMensal || e.TotalInstallments > 1 {
		return true
	}
	switch e.Categoria {
	case "Fatura do Cartão", "Assinaturas Fixas", "AssinaturaFixa", "Contas Fixas / Recorrentes", "ContaMes":
		return true
	}
	return false
}

func arred1(v float64) float64 { return math.Round(v*10) / 10 }
func arred2(v float64) float64 { return math.Round(v*100) / 100 }

func fmtBRL(centavos int64) string {
	neg := centavos < 0
	if neg {
		centavos = -centavos
	}
	reais := centavos / 100
	resto := centavos % 100
	s := fmt.Sprintf("%d", reais)
	var b strings.Builder
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(ch)
	}
	if neg {
		return fmt.Sprintf("-R$ %s,%02d", b.String(), resto)
	}
	return fmt.Sprintf("R$ %s,%02d", b.String(), resto)
}
