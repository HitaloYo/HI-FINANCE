package statement

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"

	"hi-finance/internal/models"
)

// Fatura é o resultado da leitura de um arquivo de fatura de cartão de crédito.
type Fatura struct {
	Formato       string
	Banco         string
	Conta         string // identificador do cartão no arquivo (ACCTID)
	Fechamento    string // YYYY-MM-DD
	Vencimento    string // YYYY-MM-DD, vazio se o arquivo não informar
	TotalCentavos int64  // valor a pagar (positivo)
	Itens         []ItemFatura
}

// ItemFatura é uma compra da fatura. Valor positivo = compra; negativo = estorno/crédito.
type ItemFatura struct {
	Data          string
	Descricao     string
	Parcela       string
	ValorCentavos int64
}

var (
	reNomeFatura = regexp.MustCompile(`(?i)^nubank_(\d{4}-\d{2}-\d{2})`)
	reParcela    = regexp.MustCompile(`(?i)\s*-?\s*parcela\s+(\d+\s*/\s*\d+)\s*$`)
)

// EhFatura diz se o arquivo é uma fatura de cartão (e não um extrato de conta).
func EhFatura(nome string, dados []byte) bool {
	if reNomeFatura.MatchString(filepath.Base(nome)) {
		return true
	}
	texto := strings.ToUpper(paraUTF8(dados))
	if strings.Contains(texto, "<CREDITCARDMSGSRSV1>") || strings.Contains(texto, "<CCSTMTRS>") {
		return true
	}
	primeira := strings.SplitN(strings.TrimPrefix(texto, "\ufeff"), "\n", 2)[0]
	return normalizar(strings.TrimSpace(primeira)) == "date,title,amount"
}

// ehPagamentoFatura identifica o crédito do pagamento da fatura anterior, que não é compra.
func ehPagamentoFatura(desc string) bool {
	n := normalizar(desc)
	return strings.HasPrefix(n, "pagamento recebido") || strings.HasPrefix(n, "pagamento da fatura") ||
		strings.HasPrefix(n, "pagamento de fatura") || strings.HasPrefix(n, "pagamento efetuado")
}

// LerFatura lê uma fatura em OFX (cartão de crédito) ou no CSV do Nubank (date,title,amount).
func LerFatura(nome string, dados []byte) (*Fatura, error) {
	texto := strings.TrimPrefix(paraUTF8(dados), "\ufeff")
	upper := strings.ToUpper(texto)
	f := &Fatura{}
	var totalArquivo *int64

	if strings.Contains(upper, "<OFX>") || strings.HasPrefix(strings.TrimSpace(upper), "OFXHEADER") {
		ex, err := lerOFX(texto)
		if err != nil {
			return nil, err
		}
		f.Formato, f.Banco, f.Fechamento = "ofx", ex.Banco, ex.PeriodoFim
		f.Conta = tagOFX(texto, "ACCTID")
		if nomeBanco, ok := bancosPorCodigo[strings.TrimLeft(tagOFX(texto, "FID"), "0")]; ok {
			f.Banco = nomeBanco
		}
		if ex.SaldoFinalCentavos != nil {
			v := -*ex.SaldoFinalCentavos // saldo negativo = valor devido
			totalArquivo = &v
		}
		for _, t := range ex.Transacoes {
			adicionarItem(f, t.Data, t.Descricao, -t.ValorCentavos)
		}
	} else {
		ex, err := lerCSV(texto)
		if err != nil {
			return nil, err
		}
		f.Formato = "csv"
		for _, t := range ex.Transacoes {
			adicionarItem(f, t.Data, t.Descricao, t.ValorCentavos) // no CSV da fatura, compra é positiva
		}
	}

	if m := reNomeFatura.FindStringSubmatch(filepath.Base(nome)); m != nil {
		f.Vencimento = m[1]
		if f.Banco == "" || strings.Contains(strings.ToUpper(f.Banco), "NU PAGAMENTOS") {
			f.Banco = "Nubank"
		}
	}
	if len(f.Itens) == 0 {
		return nil, errors.New("nenhuma compra encontrada na fatura")
	}

	var soma int64
	ultima := ""
	for _, it := range f.Itens {
		soma += it.ValorCentavos
		if it.Data > ultima {
			ultima = it.Data
		}
	}
	f.TotalCentavos = soma
	if totalArquivo != nil && *totalArquivo > 0 {
		f.TotalCentavos = *totalArquivo
	}
	if f.Fechamento == "" {
		f.Fechamento = ultima
	}
	return f, nil
}

func adicionarItem(f *Fatura, data, desc string, valor int64) {
	if valor == 0 || (valor < 0 && ehPagamentoFatura(desc)) {
		return
	}
	it := ItemFatura{Data: data, Descricao: strings.TrimSpace(desc), ValorCentavos: valor}
	if m := reParcela.FindStringSubmatch(it.Descricao); m != nil {
		it.Parcela = strings.ReplaceAll(m[1], " ", "")
		it.Descricao = strings.TrimSpace(strings.TrimSuffix(it.Descricao, m[0]))
	}
	if it.Descricao == "" {
		it.Descricao = "Compra no cartão"
	}
	f.Itens = append(f.Itens, it)
}

// ChaveRegraCartao é a chave das regras aprendidas para compras no cartão.
func ChaveRegraCartao(descricao string) string {
	return "cartao:" + normalizar(descricao)
}

// CategoriaItemCartao sugere a categoria de uma compra do cartão.
func CategoriaItemCartao(regras map[string]models.StatementRule, descricao string) string {
	if r, ok := regras[ChaveRegraCartao(descricao)]; ok && r.Categoria != "" {
		return r.Categoria
	}
	cat, _ := SugerirCategoria(Descricao{Natureza: "cartao", Contraparte: descricao}, descricao)
	return cat
}

// ResultadoFatura descreve o que a importação de uma fatura fez.
type ResultadoFatura struct {
	Fatura       models.CreditCardInvoice
	Cartao       models.CreditCard
	Atualizada   bool // a fatura do mês já existia e foi substituída
	CartaoCriado bool
}

// ImportarFatura grava a fatura no cartão correspondente (criando o cartão se preciso),
// substitui as compras se a fatura do mês já existir e mantém a conta a pagar sincronizada.
// Faturas com vencimento já passado entram como pagas; a do mês corrente fica aberta.
func ImportarFatura(db *gorm.DB, nome string, dados []byte) (*ResultadoFatura, error) {
	f, err := LerFatura(nome, dados)
	if err != nil {
		return nil, err
	}
	res := &ResultadoFatura{}

	err = db.Transaction(func(tx *gorm.DB) error {
		cartao, criado, err := acharOuCriarCartao(tx, f)
		if err != nil {
			return err
		}
		res.Cartao, res.CartaoCriado = *cartao, criado

		venc := f.Vencimento
		if venc == "" {
			venc = vencimentoPeloCartao(f.Fechamento, cartao.DiaVencimento)
		}
		mes := venc[:7]
		hoje := time.Now().Format("2006-01-02")

		var inv models.CreditCardInvoice
		existe := tx.Where("card_id = ? AND mes_referencia = ?", cartao.ID, mes).Limit(1).Find(&inv).RowsAffected == 1
		if existe {
			res.Atualizada = true
			if err := tx.Where("invoice_id = ?", inv.ID).Delete(&models.CreditCardInvoiceItem{}).Error; err != nil {
				return err
			}
		} else {
			inv = models.CreditCardInvoice{CardID: cartao.ID, MesReferencia: mes}
		}
		inv.ValorCentavos = f.TotalCentavos
		inv.DataFechamento = f.Fechamento
		inv.DataVencimento = venc
		inv.Paga = inv.Paga || venc < hoje
		inv.NomeArquivo = cortar(filepath.Base(nome), 255)
		inv.QtdItens = len(f.Itens)
		if err := tx.Save(&inv).Error; err != nil {
			return err
		}

		var regrasLista []models.StatementRule
		tx.Where("padrao LIKE ?", "cartao:%").Find(&regrasLista)
		regras := map[string]models.StatementRule{}
		for _, r := range regrasLista {
			regras[r.Padrao] = r
		}
		usadas := map[string]bool{}
		itens := make([]models.CreditCardInvoiceItem, 0, len(f.Itens))
		for _, it := range f.Itens {
			cat := CategoriaItemCartao(regras, it.Descricao)
			usadas[cat] = true
			itens = append(itens, models.CreditCardInvoiceItem{
				InvoiceID:     inv.ID,
				Data:          it.Data,
				Descricao:     cortar(tituloLegivel(it.Descricao), 255),
				Parcela:       it.Parcela,
				ValorCentavos: it.ValorCentavos,
				Categoria:     cat,
			})
		}
		for cat := range usadas {
			garantirCategoria(tx, cat)
		}
		if err := tx.CreateInBatches(&itens, 100).Error; err != nil {
			return err
		}
		garantirCategoria(tx, CatFatura)

		if err := sincronizarDespesaFatura(tx, cartao, &inv); err != nil {
			return err
		}
		inv.Itens = itens
		res.Fatura = inv
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func acharOuCriarCartao(tx *gorm.DB, f *Fatura) (*models.CreditCard, bool, error) {
	var c models.CreditCard
	if f.Conta != "" && tx.Where("conta_arquivo = ?", f.Conta).Limit(1).Find(&c).RowsAffected == 1 {
		return &c, false, nil
	}

	// Cartão cadastrado à mão ainda sem vínculo: usa o do mesmo banco, ou o único que existir.
	var livres []models.CreditCard
	tx.Where("conta_arquivo = '' OR conta_arquivo IS NULL").Order("id").Find(&livres)
	var escolhido *models.CreditCard
	banco := normalizar(f.Banco)
	for i := range livres {
		if banco != "" && strings.Contains(normalizar(livres[i].Nome), banco) {
			escolhido = &livres[i]
			break
		}
	}
	if escolhido == nil && len(livres) == 1 {
		var total int64
		tx.Model(&models.CreditCard{}).Count(&total)
		if total == 1 {
			escolhido = &livres[0]
		}
	}
	if escolhido != nil {
		if f.Conta != "" {
			escolhido.ContaArquivo = f.Conta
			if err := tx.Save(escolhido).Error; err != nil {
				return nil, false, err
			}
		}
		return escolhido, false, nil
	}

	nome := f.Banco
	if nome == "" {
		nome = "Cartão de crédito"
	}
	c = models.CreditCard{
		Nome:          nome,
		DiaFechamento: diaDe(f.Fechamento, 1),
		DiaVencimento: diaDe(f.Vencimento, 0),
		CorHex:        "#030d4f",
		ContaArquivo:  f.Conta,
	}
	if c.DiaVencimento == 0 {
		c.DiaVencimento = diaDe(somarDias(f.Fechamento, 7), 10)
	}
	if strings.EqualFold(nome, "Nubank") {
		c.CorHex = "#820ad1"
	}
	if err := tx.Create(&c).Error; err != nil {
		return nil, false, err
	}
	return &c, true, nil
}

// sincronizarDespesaFatura mantém uma despesa "a pagar" com o valor da fatura.
// Se o extrato já tiver lançado o pagamento como despesa, reaproveita esse lançamento.
func sincronizarDespesaFatura(tx *gorm.DB, cartao *models.CreditCard, inv *models.CreditCardInvoice) error {
	descricao := fmt.Sprintf("Fatura %s (%s)", cartao.Nome, mesCurtoPT(inv.MesReferencia))
	var exp models.Expense
	temDespesa := inv.ExpenseID != nil && tx.Limit(1).Find(&exp, *inv.ExpenseID).RowsAffected == 1

	if inv.ValorCentavos <= 0 {
		if temDespesa {
			tx.Delete(&exp)
		}
		return tx.Model(inv).Update("expense_id", nil).Error
	}

	if !temDespesa {
		// Pagamento já lançado pelo extrato (mesmo valor, perto do vencimento)?
		var candidatas []models.Expense
		tx.Where("categoria = ? AND valor_total_centavos = ? AND metodo_carteira = ?", CatFatura, inv.ValorCentavos, "Livre").Find(&candidatas)
		for _, c := range candidatas {
			var n int64
			tx.Model(&models.CreditCardInvoice{}).Where("expense_id = ? AND id <> ?", c.ID, inv.ID).Count(&n)
			if n == 0 && diasEntre(c.DataVencimento, inv.DataVencimento) <= 20 {
				exp, temDespesa = c, true
				break
			}
		}
	}

	if temDespesa {
		inv.Paga = inv.Paga || exp.Quitada
	}
	exp.Descricao = descricao
	exp.Categoria = CatFatura
	exp.Quantidade = 1
	exp.ValorUnitarioCentavos = inv.ValorCentavos
	exp.ValorTotalCentavos = inv.ValorCentavos
	exp.MetodoCarteira = "Livre"
	exp.DataVencimento = inv.DataVencimento
	exp.MesReferencia = inv.MesReferencia
	exp.Quitada = inv.Paga
	if err := tx.Save(&exp).Error; err != nil {
		return err
	}
	inv.ExpenseID = &exp.ID
	return tx.Model(inv).Updates(map[string]any{"expense_id": exp.ID, "paga": inv.Paga}).Error
}

func vencimentoPeloCartao(fechamento string, diaVenc int) string {
	t, err := time.Parse("2006-01-02", fechamento)
	if err != nil {
		t = time.Now()
	}
	if diaVenc < 1 {
		return t.AddDate(0, 0, 7).Format("2006-01-02")
	}
	v := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	if diaVenc <= t.Day() {
		v = v.AddDate(0, 1, 0)
	}
	ultimo := v.AddDate(0, 1, -1).Day()
	if diaVenc > ultimo {
		diaVenc = ultimo
	}
	return time.Date(v.Year(), v.Month(), diaVenc, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
}

func diaDe(data string, padrao int) int {
	if len(data) != 10 {
		return padrao
	}
	var d int
	if _, err := fmt.Sscanf(data[8:], "%d", &d); err != nil || d < 1 {
		return padrao
	}
	return d
}

func somarDias(data string, n int) string {
	t, err := time.Parse("2006-01-02", data)
	if err != nil {
		return ""
	}
	return t.AddDate(0, 0, n).Format("2006-01-02")
}

func mesCurtoPT(ym string) string {
	meses := []string{"jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez"}
	var a, m int
	if _, err := fmt.Sscanf(ym, "%d-%d", &a, &m); err != nil || m < 1 || m > 12 {
		return ym
	}
	return fmt.Sprintf("%s/%02d", meses[m-1], a%100)
}
