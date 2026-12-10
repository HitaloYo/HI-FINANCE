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

// GetSummary consolida saldos, despesas, rendas e compras futuras para o mês.
func GetSummary(db *gorm.DB, month string) (*SummaryResponse, error) {
	if month == "" {
		month = time.Now().Format("2006-01")
	}

	var incomes []models.Income
	if err := db.Where("mes_referencia = ?", month).Order("dia_recebimento asc").Find(&incomes).Error; err != nil {
		return nil, err
	}

	var expenses []models.Expense
	if err := db.Where("mes_referencia = ?", month).Order("data_vencimento asc").Find(&expenses).Error; err != nil {
		return nil, err
	}

	var purchases []models.FuturePurchase
	if err := db.Preload("Deposits").Order("created_at desc").Find(&purchases).Error; err != nil {
		return nil, err
	}

	// 1. Cálculo de Saldos (com saldo trazido do mês anterior na carteira Livre)
	saldoAnteriorLivre := calcularSaldoAnteriorLivre(db, month)
	var saldoLivreReal, saldoVAReal, saldoVRReal, saldoVTReal int64
	var saldoLivrePrevisto, saldoVAPrevisto, saldoVRPrevisto, saldoVTPrevisto int64
	var totalDespesasLivre, totalRendasLivre int64

	for _, inc := range incomes {
		isLivre := inc.CategoriaCarteira == "Salario" || inc.CategoriaCarteira == "Extra"
		if isLivre {
			totalRendasLivre += inc.ValorCentavos
			saldoLivrePrevisto += inc.ValorCentavos
			if inc.Recebido {
				saldoLivreReal += inc.ValorCentavos
			}
		} else if inc.CategoriaCarteira == "VA" {
			saldoVAPrevisto += inc.ValorCentavos
			if inc.Recebido {
				saldoVAReal += inc.ValorCentavos
			}
		} else if inc.CategoriaCarteira == "VR" {
			saldoVRPrevisto += inc.ValorCentavos
			if inc.Recebido {
				saldoVRReal += inc.ValorCentavos
			}
		} else if inc.CategoriaCarteira == "VT" {
			saldoVTPrevisto += inc.ValorCentavos
			if inc.Recebido {
				saldoVTReal += inc.ValorCentavos
			}
		}
	}

	var allCategories []models.ExpenseCategory
	db.Order("nome asc").Find(&allCategories)
	var finConfig models.FinanceConfig
	if err := db.First(&finConfig).Error; err != nil {
		finConfig = models.FinanceConfig{AtivaVA: true, AtivaVR: true, AtivaVT: true, MetaPoupancaPercentual: 20}
	}
	catColorMap := map[string]string{
		"ContaMes": "#030d4f", "CompraItem": "#ffc52c", "AssinaturaFixa": "#820ad1",
	}
	for _, c := range allCategories {
		catColorMap[c.Nome] = c.CorHex
	}
	if cor, ok := catColorMap["Contas Fixas / Recorrentes"]; ok {
		catColorMap["ContaMes"] = cor
	}
	if cor, ok := catColorMap["Gastos Avulsos / Compras"]; ok {
		catColorMap["CompraItem"] = cor
	}
	if cor, ok := catColorMap["Assinaturas Fixas"]; ok {
		catColorMap["AssinaturaFixa"] = cor
	}

	// Faturas importadas de arquivo têm as compras com categoria: o gráfico usa essas
	// categorias no lugar de um bloco único "Fatura do Cartão".
	itensPorDespesa := map[uint][]models.CreditCardInvoiceItem{}
	if len(expenses) > 0 {
		ids := make([]uint, 0, len(expenses))
		for _, e := range expenses {
			ids = append(ids, e.ID)
		}
		var faturas []models.CreditCardInvoice
		db.Preload("Itens").Where("expense_id IN ?", ids).Find(&faturas)
		for _, f := range faturas {
			if f.ExpenseID != nil && len(f.Itens) > 0 {
				itensPorDespesa[*f.ExpenseID] = f.Itens
			}
		}
	}

	gastosCatMap := make(map[string]*CategoriaGasto)
	somarCategoria := func(categoria, carteira string, valor int64) {
		cg, ok := gastosCatMap[categoria]
		if !ok {
			cor := catColorMap[categoria]
			if cor == "" {
				cor = "#030d4f"
			}
			cg = &CategoriaGasto{Categoria: categoria, CorHex: cor, Carteiras: make(map[string]int64)}
			gastosCatMap[categoria] = cg
		}
		cg.Total += valor
		cg.Carteiras[carteira] += valor
	}
	var totalDespesasMes int64
	var contasPendentes []models.Expense

	for _, exp := range expenses {
		total := exp.ValorTotalCentavos
		totalDespesasMes += total

		if itens, ok := itensPorDespesa[exp.ID]; ok {
			restante := total
			for _, it := range itens {
				somarCategoria(it.Categoria, exp.MetodoCarteira, it.ValorCentavos)
				restante -= it.ValorCentavos
			}
			if restante != 0 {
				somarCategoria(exp.Categoria, exp.MetodoCarteira, restante) // juros, IOF ou diferença de arredondamento
			}
		} else {
			somarCategoria(exp.Categoria, exp.MetodoCarteira, total)
		}

		if exp.MetodoCarteira == "Livre" {
			totalDespesasLivre += total
			saldoLivrePrevisto -= total
			if exp.Quitada {
				saldoLivreReal -= total
			}
		} else if exp.MetodoCarteira == "VA" {
			saldoVAPrevisto -= total
			if exp.Quitada {
				saldoVAReal -= total
			}
		} else if exp.MetodoCarteira == "VR" {
			saldoVRPrevisto -= total
			if exp.Quitada {
				saldoVRReal -= total
			}
		} else if exp.MetodoCarteira == "VT" {
			saldoVTPrevisto -= total
			if exp.Quitada {
				saldoVTReal -= total
			}
		}

		if !exp.Quitada {
			contasPendentes = append(contasPendentes, exp)
		}
	}

	sobraMensalLivre := totalRendasLivre - totalDespesasLivre

	// 2. Gastos por Categoria com percentual
	var listaGastos []CategoriaGasto
	for _, cg := range gastosCatMap {
		if cg.Total <= 0 {
			continue
		}
		if totalDespesasMes > 0 {
			cg.Percentual = math.Round((float64(cg.Total)/float64(totalDespesasMes))*1000) / 10
		}
		listaGastos = append(listaGastos, *cg)
	}
	sort.Slice(listaGastos, func(i, j int) bool {
		return listaGastos[i].Total > listaGastos[j].Total
	})

	// 3. Rendas com progresso
	var rendasProgresso []RendaProgresso
	for _, inc := range incomes {
		var perc float64
		var recebido int64
		if inc.Recebido {
			recebido = inc.ValorCentavos
			perc = 100.0
		}
		rendasProgresso = append(rendasProgresso, RendaProgresso{
			ID:                inc.ID,
			Descricao:         inc.Descricao,
			CategoriaCarteira: inc.CategoriaCarteira,
			Tipo:              inc.Tipo,
			DiaRecebimento:    inc.DiaRecebimento,
			Previsto:          inc.ValorCentavos,
			Recebido:          recebido,
			Percentual:        perc,
			RecebidoBool:      inc.Recebido,
		})
	}

	// 4. Transações unificadas
	var transacoes []TransacaoItem
	for _, inc := range incomes {
		dt := fmt.Sprintf("%s-%02d", month, inc.DiaRecebimento)
		transacoes = append(transacoes, TransacaoItem{
			ID:              inc.ID,
			Tipo:            "renda",
			Descricao:       inc.Descricao,
			ValorCentavos:   inc.ValorCentavos,
			Carteira:        inc.CategoriaCarteira,
			Data:            dt,
			StatusConcluido: inc.Recebido,
		})
	}
	for _, exp := range expenses {
		transacoes = append(transacoes, TransacaoItem{
			ID:              exp.ID,
			Tipo:            "despesa",
			Descricao:       exp.Descricao,
			ValorCentavos:   exp.ValorTotalCentavos,
			Carteira:        exp.MetodoCarteira,
			Data:            exp.DataVencimento,
			StatusConcluido: exp.Quitada,
		})
	}
	sort.Slice(transacoes, func(i, j int) bool {
		return transacoes[i].Data < transacoes[j].Data
	})

	// 5. Viabilidade de Compras Futuras
	comprasViab := make([]CompraFuturaViabilidade, 0)
	var totalReservado int64
	for _, p := range purchases {
		totalReservado += p.ValorJaReservadoCentavos
		faltante := p.CustoTotalEstimadoCentavos - p.ValorJaReservadoCentavos
		if faltante < 0 {
			faltante = 0
		}

		meses, semPrazo := calcularMesesRestantes(month, p.PrazoDesejado)
		poupanca := int64(0)
		if faltante > 0 && meses > 0 {
			poupanca = int64(math.Ceil(float64(faltante) / float64(meses)))
		}

		// Déficit acumulado de aportes de meses anteriores
		var metaAcumuladaAnterior, aportadoAcumuladoAnterior int64
		for _, dep := range p.Deposits {
			if dep.MesReferencia < month {
				metaAcumuladaAnterior += dep.MetaSugeridaCentavos
				aportadoAcumuladoAnterior += dep.ValorAportadoCentavos
			}
		}
		deficit := metaAcumuladaAnterior - aportadoAcumuladoAnterior
		if deficit < 0 {
			deficit = 0
		}
		parcelaRecup := poupanca + deficit

		cabe := poupanca <= sobraMensalLivre
		percRes := float64(0)
		if p.CustoTotalEstimadoCentavos > 0 {
			percRes = math.Round((float64(p.ValorJaReservadoCentavos)/float64(p.CustoTotalEstimadoCentavos))*1000) / 10
			if percRes > 100 {
				percRes = 100
			}
		}

		comprasViab = append(comprasViab, CompraFuturaViabilidade{
			FuturePurchase:             p,
			Faltante:                   faltante,
			MesesRestantes:             meses,
			SemPrazo:                   semPrazo,
			PoupancaMensalNecessaria:   poupanca,
			DeficitCentavos:            deficit,
			ParcelaRecuperacaoCentavos: parcelaRecup,
			CabeNoBolso:                cabe,
			PercentualReservado:        percRes,
		})
	}

	saude := calcularSaudeFinanceira(db, contextoSaude{
		Month:               month,
		SaldoAnteriorLivre:  saldoAnteriorLivre,
		SaldoLivre:          saldoAnteriorLivre + saldoLivreReal,
		SaldoProjetadoLivre: saldoAnteriorLivre + saldoLivrePrevisto,
		SaldoVA:             saldoVAReal,
		SaldoVT:             saldoVTReal,
		TotalRendasLivre:    totalRendasLivre,
		TotalDespesasLivre:  totalDespesasLivre,
		TotalReservado:      totalReservado,
		Incomes:             incomes,
		Expenses:            expenses,
		GastosPorCategoria:  listaGastos,
		Config:              finConfig,
	}, time.Now())

	return &SummaryResponse{
		MesReferencia:       month,
		SaldoAnteriorLivre:  saldoAnteriorLivre,
		ResultadoMesLivre:   saldoLivreReal,
		SaldoLivre:          saldoAnteriorLivre + saldoLivreReal,
		SaldoVA:             saldoVAReal,
		SaldoVR:             saldoVRReal,
		SaldoVT:             saldoVTReal,
		SaldoProjetadoLivre: saldoAnteriorLivre + saldoLivrePrevisto,
		SobraMensalLivre:    sobraMensalLivre,
		TotalDespesasMes:    totalDespesasMes,
		TotalDespesasLivre:  totalDespesasLivre,
		GastosPorCategoria:  listaGastos,
		Rendas:              rendasProgresso,
		Transacoes:          transacoes,
		ContasPendentes:     contasPendentes,
		Despesas:            expenses,
		ComprasFuturas:      comprasViab,
		TotalReservado:      totalReservado,
		Config:              &finConfig,
		Categorias:          allCategories,
		Saude:               saude,
	}, nil
}

func calcularMesesRestantes(mesAtual, prazo string) (int, bool) {
	if strings.TrimSpace(prazo) == "" {
		return 1, true
	}
	tAtual, err1 := time.Parse("2006-01", mesAtual)
	tPrazo, err2 := time.Parse("2006-01", prazo)
	if err1 != nil || err2 != nil {
		return 1, true
	}

	diffAnos := tPrazo.Year() - tAtual.Year()
	diffMeses := int(tPrazo.Month()) - int(tAtual.Month())
	totalMeses := diffAnos*12 + diffMeses

	if totalMeses <= 0 {
		return 1, false
	}
	return totalMeses, false
}

// calcularSaldoAnteriorLivre devolve o saldo que veio para a conta corrente no início do mês.
// Quando o mês imediatamente anterior tem extrato bancário aplicado com saldo final informado,
// usa essa âncora real do banco (evitando propagar transferências ignoradas de RDB/caixinhas).
// Caso o usuário ainda não use extratos com saldo final, soma o fluxo realizado dos meses anteriores.
func calcularSaldoAnteriorLivre(db *gorm.DB, month string) int64 {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return 0
	}
	prevMonth := t.AddDate(0, -1, 0).Format("2006-01")

	var impsPrev []models.StatementImport
	db.Where("mes_referencia = ? AND status = ? AND saldo_final_centavos IS NOT NULL", prevMonth, "aplicado").
		Order("periodo_fim desc, id desc").
		Limit(1).
		Find(&impsPrev)
	if len(impsPrev) > 0 && impsPrev[0].SaldoFinalCentavos != nil {
		return *impsPrev[0].SaldoFinalCentavos
	}

	var qtdAncorasAntes int64
	db.Model(&models.StatementImport{}).
		Where("mes_referencia < ? AND status = ? AND saldo_final_centavos IS NOT NULL", month, "aplicado").
		Count(&qtdAncorasAntes)
	if qtdAncorasAntes > 0 {
		return 0
	}

	var recAntes, pagAntes int64
	db.Model(&models.Income{}).
		Where("mes_referencia < ? AND recebido = ? AND categoria_carteira IN ?", month, true, []string{"Salario", "Extra", ""}).
		Select("COALESCE(SUM(valor_centavos), 0)").
		Scan(&recAntes)
	db.Model(&models.Expense{}).
		Where("mes_referencia < ? AND quitada = ? AND metodo_carteira = ?", month, true, "Livre").
		Select("COALESCE(SUM(valor_total_centavos), 0)").
		Scan(&pagAntes)
	return recAntes - pagAntes
}
