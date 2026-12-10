package statement

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"hi-finance/internal/models"
)

// ErrNadaNovo indica que todas as transações do arquivo já tinham sido importadas.
var ErrNadaNovo = errors.New("todas as transações deste extrato já foram importadas antes")

// Importar lê o arquivo, descarta transações já importadas e grava o extrato
// em revisão, com uma sugestão de lançamento para cada linha.
func Importar(db *gorm.DB, nomeArquivo string, dados []byte, mesInformado string) (*models.StatementImport, error) {
	ext, err := Ler(nomeArquivo, dados)
	if err != nil {
		return nil, err
	}

	imp := &models.StatementImport{
		Banco:              ext.Banco,
		Conta:              ext.Conta,
		Formato:            ext.Formato,
		NomeArquivo:        nomeArquivo,
		MesReferencia:      ext.MesPredominante(),
		PeriodoInicio:      ext.PeriodoInicio,
		PeriodoFim:         ext.PeriodoFim,
		SaldoFinalCentavos: ext.SaldoFinalCentavos,
		Status:             "revisao",
		ConteudoOriginal:   string(dados),
	}
	if len(mesInformado) == 7 {
		// Mês escolhido pelo usuário: só entram as movimentações desse mês.
		// As demais ficam de fora sem serem marcadas, e podem ser importadas no mês delas.
		imp.MesReferencia = mesInformado
		var doMes []Transacao
		for _, t := range ext.Transacoes {
			if strings.HasPrefix(t.Data, mesInformado) {
				doMes = append(doMes, t)
			} else {
				imp.QtdForaDoMes++
			}
		}
		if len(doMes) == 0 {
			return nil, fmt.Errorf("o arquivo não tem movimentações em %s/%s (ele vai de %s a %s)",
				mesInformado[5:7], mesInformado[:4], dataBR(ext.PeriodoInicio), dataBR(ext.PeriodoFim))
		}
		ext.Transacoes = doMes
	}

	// Duplicidade: mesma conta + mesma chave (FITID/Identificador ou hash).
	chaves := make([]string, len(ext.Transacoes))
	for i, t := range ext.Transacoes {
		chaves[i] = t.Chave
	}
	var existentes []string
	db.Model(&models.StatementTransaction{}).
		Where("conta = ? AND chave IN ?", ext.Conta, chaves).
		Pluck("chave", &existentes)
	jaVistas := map[string]bool{}
	for _, c := range existentes {
		jaVistas[c] = true
	}

	ctx := novoContexto(db)
	var linhas []models.StatementTransaction
	for _, t := range ext.Transacoes {
		if jaVistas[t.Chave] {
			imp.QtdDuplicadas++
			continue
		}
		linhas = append(linhas, ctx.sugerir(t, ext.Conta))
	}
	if len(linhas) == 0 {
		return nil, ErrNadaNovo
	}
	marcarIdaEVolta(linhas)
	imp.TotalEntradas, imp.TotalSaidas = somarTotaisEfetivos(linhas)

	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(imp).Error; err != nil {
			return err
		}
		for i := range linhas {
			linhas[i].ImportID = imp.ID
		}
		return tx.CreateInBatches(&linhas, 100).Error
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao salvar extrato: %w", err)
	}
	imp.Transacoes = linhas
	return imp, nil
}

// contexto carrega o que é necessário para sugerir lançamentos sem consultar o banco a cada linha.
type contexto struct {
	regras       map[string]models.StatementRule
	despesas     []models.Expense
	rendas       []models.Income
	despesaUsada map[uint]bool
	rendaUsada   map[uint]bool
	vencFaturas  []string // vencimentos das faturas importadas de arquivo
}

func novoContexto(db *gorm.DB) *contexto {
	c := &contexto{regras: map[string]models.StatementRule{}, despesaUsada: map[uint]bool{}, rendaUsada: map[uint]bool{}}
	var regras []models.StatementRule
	db.Find(&regras)
	for _, r := range regras {
		c.regras[r.Padrao] = r
	}

	// Lançamentos que já estão ligados a alguma linha de extrato não podem ser ligados de novo.
	var vinculadas []uint
	db.Model(&models.StatementTransaction{}).Where("expense_id IS NOT NULL").Pluck("expense_id", &vinculadas)
	for _, id := range vinculadas {
		c.despesaUsada[id] = true
	}
	var rendasVinc []uint
	db.Model(&models.StatementTransaction{}).Where("income_id IS NOT NULL").Pluck("income_id", &rendasVinc)
	for _, id := range rendasVinc {
		c.rendaUsada[id] = true
	}

	limite := time.Now().AddDate(-1, 0, 0).Format("2006-01")
	db.Where("mes_referencia >= ? AND (metodo_carteira = ? OR metodo_carteira = '')", limite, "Livre").Find(&c.despesas)
	db.Where("mes_referencia >= ? AND categoria_carteira IN ?", limite, []string{"Salario", "Extra", ""}).Find(&c.rendas)
	db.Model(&models.CreditCardInvoice{}).Where("nome_arquivo <> ''").Pluck("data_vencimento", &c.vencFaturas)
	return c
}

func (c *contexto) sugerir(t Transacao, conta string) models.StatementTransaction {
	d := InterpretarDescricao(t.Descricao)
	l := models.StatementTransaction{
		Conta:             conta,
		Chave:             t.Chave,
		Data:              t.Data,
		ValorCentavos:     t.ValorCentavos,
		DescricaoOriginal: cortar(t.Descricao, 500),
		Descricao:         cortar(d.Limpa, 255),
		Natureza:          d.Natureza,
		Contraparte:       cortar(d.Contraparte, 255),
		Status:            models.StatusLinhaPendente,
	}

	// 1. Conta/renda já cadastrada com o mesmo valor → vincular.
	if t.ValorCentavos < 0 {
		if exp := c.acharDespesa(t, d); exp != nil {
			l.Acao = models.AcaoVincular
			l.ExpenseID = &exp.ID
			l.Categoria = exp.Categoria
			l.Descricao = cortar(exp.Descricao, 255)
			if exp.Quitada {
				l.Motivo = "já lançada como paga em " + dataBR(exp.DataVencimento)
			} else {
				l.Motivo = "conta a pagar com vencimento em " + dataBR(exp.DataVencimento)
			}
			return l
		}
	} else if inc := c.acharRenda(t, d); inc != nil {
		l.Acao = models.AcaoVincular
		l.IncomeID = &inc.ID
		l.CarteiraRenda = inc.CategoriaCarteira
		l.Descricao = cortar(inc.Descricao, 255)
		if inc.Recebido {
			l.Motivo = fmt.Sprintf("já lançada como recebida em %02d/%s", inc.DiaRecebimento, inc.MesReferencia[5:7])
		} else {
			l.Motivo = "renda prevista de mesmo valor"
		}
		return l
	}

	// 2. Regra aprendida em importações anteriores.
	if r, ok := c.regras[ChaveRegra(d)]; ok {
		l.Acao = r.Acao
		l.Categoria = r.Categoria
		l.CarteiraRenda = r.Carteira
		l.Motivo = "você classificou assim antes"
		if l.Acao == "" || l.Acao == models.AcaoVincular {
			l.Acao = acaoPadrao(t)
		}
		return l
	}

	// 3. Heurísticas.
	switch d.Natureza {
	case "investimento", "resgate":
		l.Acao = models.AcaoIgnorar
		l.Motivo = "movimentação entre sua conta e investimentos"
		return l
	}
	if t.ValorCentavos < 0 {
		l.Acao = models.AcaoDespesa
		l.Categoria, l.Motivo = SugerirCategoria(d, t.Descricao)
		if d.Natureza == "fatura" {
			l.Motivo = "pagamento de fatura sem fatura cadastrada de mesmo valor"
			// Com a fatura importada, os gastos já estão contados nela: o pagamento não é um gasto novo.
			for _, v := range c.vencFaturas {
				if diasEntre(v, t.Data) <= 20 {
					l.Acao = models.AcaoIgnorar
					l.Motivo = "pagamento de fatura; as compras já estão na fatura importada"
					break
				}
			}
		}
	} else {
		l.Acao = models.AcaoRenda
		l.CarteiraRenda = "Extra"
		if !d.Pessoa && (d.Natureza == "transf_recebida" || d.Natureza == "pix_recebido") && t.ValorCentavos >= 50000 {
			l.CarteiraRenda = "Salario"
			l.Motivo = "valor alto recebido de empresa"
		}
		if d.Natureza == "estorno" {
			l.Motivo = "estorno/reembolso"
		}
	}
	return l
}

func acaoPadrao(t Transacao) string {
	if t.ValorCentavos < 0 {
		return models.AcaoDespesa
	}
	return models.AcaoRenda
}

// acharDespesa procura uma despesa da carteira Livre com o mesmo valor e vencimento
// até 12 dias de distância. Prefere contas não pagas e com nome parecido.
func (c *contexto) acharDespesa(t Transacao, d Descricao) *models.Expense {
	valor := -t.ValorCentavos
	var melhor *models.Expense
	melhorPontos := -1 << 30
	for i := range c.despesas {
		e := &c.despesas[i]
		if c.despesaUsada[e.ID] || e.ValorTotalCentavos != valor {
			continue
		}
		dist := diasEntre(e.DataVencimento, t.Data)
		if dist < 0 || dist > 12 {
			continue
		}
		pontos := -dist
		faturaCartao := d.Natureza == "fatura" && e.Categoria == CatFatura
		if faturaCartao {
			pontos += 30
		}
		if !e.Quitada {
			pontos += 20
		} else if dist > 1 && !faturaCartao {
			continue // já paga: só consideramos se foi lançada na mesma data (ou se é a fatura do cartão)
		}
		if pareceMesmoNome(e.Descricao, d.Contraparte+" "+t.Descricao) {
			pontos += 15
		}
		if pontos > melhorPontos {
			melhor, melhorPontos = e, pontos
		}
	}
	if melhor != nil {
		c.despesaUsada[melhor.ID] = true
	}
	return melhor
}

// acharRenda procura uma renda da conta corrente (Salário/Extra) no mesmo mês e valor.
// Prefere rendas ainda não recebidas; rendas já marcadas como recebidas só vinculam
// dentro de 1 dia de distância (mesma regra de acharDespesa) para evitar duplicidade.
func (c *contexto) acharRenda(t Transacao, d Descricao) *models.Income {
	var melhor *models.Income
	melhorPontos := -1 << 30
	for i := range c.rendas {
		r := &c.rendas[i]
		if c.rendaUsada[r.ID] || r.ValorCentavos != t.ValorCentavos || r.MesReferencia != t.Data[:7] {
			continue
		}
		if r.CategoriaCarteira != "" && r.CategoriaCarteira != "Salario" && r.CategoriaCarteira != "Extra" {
			continue
		}
		dataRenda := dataNoMes(r.MesReferencia, r.DiaRecebimento)
		dist := diasEntre(dataRenda, t.Data)
		if r.Recebido && dist > 1 {
			continue
		}
		pontos := -dist
		if !r.Recebido {
			pontos += 20
		}
		if pareceMesmoNome(r.Descricao, d.Contraparte+" "+t.Descricao) {
			pontos += 15
		}
		if pontos > melhorPontos {
			melhor, melhorPontos = r, pontos
		}
	}
	if melhor != nil {
		c.rendaUsada[melhor.ID] = true
	}
	return melhor
}

// dataNoMes monta YYYY-MM-DD ajustando dias maiores que o fim do mês (ex.: 31 em fevereiro).
func dataNoMes(mes string, dia int) string {
	if dia < 1 {
		dia = 1
	}
	base, err := time.Parse("2006-01", mes)
	if err != nil {
		return fmt.Sprintf("%s-%02d", mes, dia)
	}
	ultimo := time.Date(base.Year(), base.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	if dia > ultimo {
		dia = ultimo
	}
	return fmt.Sprintf("%s-%02d", mes, dia)
}

// somarTotaisEfetivos soma apenas entradas e saídas que não estão marcadas como ignoradas.
func somarTotaisEfetivos(ls []models.StatementTransaction) (entradas, saidas int64) {
	for _, l := range ls {
		if l.Acao == models.AcaoIgnorar {
			continue
		}
		if l.ValorCentavos > 0 {
			entradas += l.ValorCentavos
		} else {
			saidas += -l.ValorCentavos
		}
	}
	return entradas, saidas
}

// marcarIdaEVolta ignora pares "mandei e me devolveram" (mesma pessoa, mesmo valor, até 3 dias).
func marcarIdaEVolta(ls []models.StatementTransaction) {
	for i := range ls {
		if ls[i].ValorCentavos >= 0 || ls[i].Acao != models.AcaoDespesa || ls[i].Contraparte == "" {
			continue
		}
		for j := range ls {
			if i == j || ls[j].Acao != models.AcaoRenda || ls[j].ValorCentavos != -ls[i].ValorCentavos {
				continue
			}
			if normalizar(ls[j].Contraparte) != normalizar(ls[i].Contraparte) {
				continue
			}
			if d := diasEntre(ls[i].Data, ls[j].Data); d < -3 || d > 3 {
				continue
			}
			for _, k := range []int{i, j} {
				ls[k].Acao = models.AcaoIgnorar
				ls[k].Motivo = "valor enviado e devolvido pela mesma pessoa"
			}
			break
		}
	}
}

// ---------- aplicar / desfazer / editar ----------

// Aplicar cria os lançamentos das linhas pendentes. Linhas já aplicadas não são tocadas.
func Aplicar(db *gorm.DB, importID uint) (int, error) {
	criados := 0
	err := db.Transaction(func(tx *gorm.DB) error {
		var imp models.StatementImport
		if err := tx.Preload("Transacoes", "status = ?", models.StatusLinhaPendente).First(&imp, importID).Error; err != nil {
			return errors.New("extrato não encontrado")
		}

		categorias := map[string]bool{}
		for _, l := range imp.Transacoes {
			if l.Acao == models.AcaoDespesa && l.Categoria != "" {
				categorias[l.Categoria] = true
			}
		}
		for nome := range categorias {
			garantirCategoria(tx, nome)
		}

		for _, l := range imp.Transacoes {
			l := l
			switch l.Acao {
			case models.AcaoIgnorar:
				l.Status = models.StatusLinhaIgnorada
			case models.AcaoVincular:
				if l.ExpenseID != nil {
					tx.Model(&models.Expense{}).Where("id = ?", *l.ExpenseID).Update("quitada", true)
					tx.Model(&models.CreditCardInvoice{}).Where("expense_id = ?", *l.ExpenseID).Update("paga", true)
				} else if l.IncomeID != nil {
					tx.Model(&models.Income{}).Where("id = ?", *l.IncomeID).Update("recebido", true)
				}
				l.Status = models.StatusLinhaAplicada
			case models.AcaoDespesa:
				valor := -l.ValorCentavos
				if valor <= 0 {
					return fmt.Errorf("a linha \"%s\" é uma entrada e não pode virar despesa", l.Descricao)
				}
				cat := l.Categoria
				if cat == "" {
					cat = CatAvulsos
				}
				exp := models.Expense{
					Descricao:             l.Descricao,
					Categoria:             cat,
					Quantidade:            1,
					ValorUnitarioCentavos: valor,
					ValorTotalCentavos:    valor,
					MetodoCarteira:        "Livre",
					DataVencimento:        l.Data,
					MesReferencia:         l.Data[:7],
					Quitada:               true,
				}
				if err := tx.Create(&exp).Error; err != nil {
					return err
				}
				l.ExpenseID, l.Criado, l.Status = &exp.ID, true, models.StatusLinhaAplicada
				criados++
			case models.AcaoRenda:
				if l.ValorCentavos <= 0 {
					return fmt.Errorf("a linha \"%s\" é uma saída e não pode virar renda", l.Descricao)
				}
				carteira := l.CarteiraRenda
				if carteira == "" {
					carteira = "Extra"
				}
				dia := 1
				fmt.Sscanf(l.Data[8:], "%d", &dia)
				inc := models.Income{
					Descricao:         l.Descricao,
					ValorCentavos:     l.ValorCentavos,
					Tipo:              "Avulsa",
					CategoriaCarteira: carteira,
					DiaRecebimento:    dia,
					MesReferencia:     l.Data[:7],
					Recebido:          true,
				}
				if err := tx.Create(&inc).Error; err != nil {
					return err
				}
				l.IncomeID, l.Criado, l.Status = &inc.ID, true, models.StatusLinhaAplicada
				criados++
			default:
				continue
			}
			if err := tx.Save(&l).Error; err != nil {
				return err
			}
		}
		return tx.Model(&imp).Update("status", "aplicado").Error
	})
	return criados, err
}

// Desfazer apaga o extrato, remove os lançamentos criados por ele e volta as
// contas vinculadas para "a pagar".
func Desfazer(db *gorm.DB, importID uint) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var linhas []models.StatementTransaction
		if err := tx.Where("import_id = ?", importID).Find(&linhas).Error; err != nil {
			return err
		}
		for _, l := range linhas {
			if l.Status != models.StatusLinhaAplicada {
				continue
			}
			switch {
			case l.Criado && l.ExpenseID != nil:
				tx.Delete(&models.Expense{}, *l.ExpenseID)
				tx.Model(&models.CreditCardInvoice{}).Where("expense_id = ?", *l.ExpenseID).
					Updates(map[string]any{"expense_id": nil, "paga": false})
			case l.Criado && l.IncomeID != nil:
				tx.Delete(&models.Income{}, *l.IncomeID)
			case l.ExpenseID != nil:
				tx.Model(&models.Expense{}).Where("id = ?", *l.ExpenseID).Update("quitada", false)
				tx.Model(&models.CreditCardInvoice{}).Where("expense_id = ?", *l.ExpenseID).Update("paga", false)
			case l.IncomeID != nil:
				tx.Model(&models.Income{}).Where("id = ?", *l.IncomeID).Update("recebido", false)
			}
		}
		if err := tx.Where("import_id = ?", importID).Delete(&models.StatementTransaction{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.StatementImport{}, importID).Error
	})
}

// AlteracaoLinha são os campos que o usuário pode mudar na revisão.
type AlteracaoLinha struct {
	Descricao     *string `json:"descricao"`
	Categoria     *string `json:"categoria"`
	Acao          *string `json:"acao"`
	CarteiraRenda *string `json:"carteiraRenda"`
	ExpenseID     *uint   `json:"expenseId"`
	IncomeID      *uint   `json:"incomeId"`
	Lembrar       bool    `json:"lembrar"` // salvar como regra para a contraparte
}

// AtualizarLinha aplica a edição do usuário e, se pedido, aprende a regra.
func AtualizarLinha(db *gorm.DB, linhaID uint, a AlteracaoLinha) (*models.StatementTransaction, error) {
	var l models.StatementTransaction
	if err := db.First(&l, linhaID).Error; err != nil {
		return nil, errors.New("linha não encontrada")
	}
	if l.Status != models.StatusLinhaPendente {
		return nil, errors.New("esta linha já foi lançada; desfaça a importação para alterá-la")
	}
	if a.Descricao != nil && strings.TrimSpace(*a.Descricao) != "" {
		l.Descricao = cortar(strings.TrimSpace(*a.Descricao), 255)
	}
	if a.Categoria != nil {
		l.Categoria = *a.Categoria
	}
	if a.CarteiraRenda != nil {
		l.CarteiraRenda = *a.CarteiraRenda
	}
	if a.Acao != nil {
		switch *a.Acao {
		case models.AcaoDespesa, models.AcaoRenda, models.AcaoIgnorar, models.AcaoVincular:
			l.Acao = *a.Acao
		default:
			return nil, errors.New("ação inválida")
		}
		if l.Acao == models.AcaoDespesa && l.ValorCentavos > 0 {
			return nil, errors.New("uma entrada não pode virar despesa")
		}
		if l.Acao == models.AcaoRenda && l.ValorCentavos < 0 {
			return nil, errors.New("uma saída não pode virar renda")
		}
	}
	if a.ExpenseID != nil {
		l.ExpenseID, l.IncomeID, l.Acao = a.ExpenseID, nil, models.AcaoVincular
	}
	if a.IncomeID != nil {
		l.IncomeID, l.ExpenseID, l.Acao = a.IncomeID, nil, models.AcaoVincular
	}
	if l.Acao != models.AcaoVincular {
		l.ExpenseID, l.IncomeID = nil, nil
	} else if l.ExpenseID == nil && l.IncomeID == nil {
		return nil, errors.New("escolha a conta ou renda para vincular")
	}
	l.Motivo = "ajustado por você"
	if err := db.Save(&l).Error; err != nil {
		return nil, err
	}

	var linhasImp []models.StatementTransaction
	if err := db.Where("import_id = ?", l.ImportID).Find(&linhasImp).Error; err == nil {
		ent, sai := somarTotaisEfetivos(linhasImp)
		db.Model(&models.StatementImport{}).Where("id = ?", l.ImportID).Updates(map[string]any{
			"total_entradas": ent,
			"total_saidas":   sai,
		})
	}

	if a.Lembrar && l.Acao != models.AcaoVincular {
		chave := ChaveRegra(Descricao{Natureza: l.Natureza, Contraparte: l.Contraparte})
		if chave != "" {
			var r models.StatementRule
			db.Where("padrao = ?", chave).FirstOrInit(&r, models.StatementRule{Padrao: chave})
			r.Acao, r.Categoria, r.Carteira = l.Acao, l.Categoria, l.CarteiraRenda
			db.Save(&r)
		}
	}
	return &l, nil
}

// ---------- utilitários ----------

func garantirCategoria(tx *gorm.DB, nome string) {
	var n int64
	tx.Model(&models.ExpenseCategory{}).Where("nome = ?", nome).Count(&n)
	if n > 0 {
		return
	}
	cor := CoresCategoriasNovas[nome]
	if cor == "" {
		cor = "#475569"
	}
	tx.Create(&models.ExpenseCategory{Nome: nome, CorHex: cor})
}

func diasEntre(a, b string) int {
	ta, e1 := time.Parse("2006-01-02", a)
	tb, e2 := time.Parse("2006-01-02", b)
	if e1 != nil || e2 != nil {
		return 1 << 20
	}
	d := int(tb.Sub(ta).Hours() / 24)
	if d < 0 {
		return -d
	}
	return d
}

func pareceMesmoNome(a, b string) bool {
	pa := strings.Fields(normalizar(a))
	nb := " " + normalizar(b) + " "
	for _, p := range pa {
		if len(p) >= 4 && strings.Contains(nb, p) {
			return true
		}
	}
	return false
}

func dataBR(d string) string {
	if len(d) != 10 {
		return d
	}
	return d[8:10] + "/" + d[5:7]
}

func cortar(s string, max int) string {
	if len(s) <= max {
		return s
	}
	s = s[:max]
	for !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}
