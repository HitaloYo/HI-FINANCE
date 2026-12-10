package statement

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"hi-finance/internal/models"
)

const ofxExemplo = `OFXHEADER:100
DATA:OFXSGML
<OFX><BANKMSGSRSV1><STMTTRNRS><STMTRS>
<BANKACCTFROM><BANKID>0260<ACCTID>1234567-8</BANKACCTFROM>
<BANKTRANLIST><DTSTART>20260301000000[-3:BRT]<DTEND>20260331000000[-3:BRT]
<STMTTRN><TRNTYPE>CREDIT<DTPOSTED>20260305000000[-3:BRT]<TRNAMT>3500.00<FITID>a1<MEMO>Transferência Recebida - EMPRESA EXEMPLO LTDA - 00.000.000/0001-00 - BCO EXEMPLO</STMTTRN>
<STMTTRN><TRNTYPE>DEBIT<DTPOSTED>20260306000000[-3:BRT]<TRNAMT>-42.90<FITID>a2<MEMO>Compra no débito - IFOOD *RESTAURANTE</STMTTRN>
<STMTTRN><TRNTYPE>DEBIT<DTPOSTED>20260307000000[-3:BRT]<TRNAMT>-25.00<FITID>a3<MEMO>Transferência enviada pelo Pix - FULANO DE TAL - •••.111.222-•• - BCO X</STMTTRN>
<STMTTRN><TRNTYPE>CREDIT<DTPOSTED>20260307000000[-3:BRT]<TRNAMT>25.00<FITID>a4<MEMO>Transferência recebida pelo Pix - FULANO DE TAL - •••.111.222-•• - BCO X</STMTTRN>
<STMTTRN><TRNTYPE>DEBIT<DTPOSTED>20260310000000[-3:BRT]<TRNAMT>-189.90<FITID>a5<MEMO>Pagamento de boleto efetuado - ENEL DISTRIBUICAO</STMTTRN>
</BANKTRANLIST><LEDGERBAL><BALAMT>3267.20<DTASOF>20260331</LEDGERBAL>
</STMTRS></STMTTRNRS></BANKMSGSRSV1></OFX>`

const csvExemplo = "Data,Valor,Identificador,Descrição\n" +
	"05/03/2026,3500.00,a1,Transferência Recebida - EMPRESA EXEMPLO LTDA - 00.000.000/0001-00 - BCO EXEMPLO\n" +
	"06/03/2026,-42.90,a2,Compra no débito - IFOOD *RESTAURANTE\n" +
	"12/03/2026,-8.74,a6,Transferência enviada pelo Pix - UBER DO BRASIL TECNOLOGIA LTDA. - 17.895.646/0001-87 - ADYEN\n"

func TestParseValor(t *testing.T) {
	casos := map[string]int64{
		"1.234,56": 123456, "-1234.56": -123456, "R$ 12,00": 1200, "(12,00)": -1200,
		"2088.52": 208852, "-7.00": -700, "15": 1500, "0,5": 50, "12,30-": -1230,
	}
	for in, want := range casos {
		got, err := ParseValor(in, in != "1.234,56" && in != "R$ 12,00" && in != "(12,00)" && in != "0,5" && in != "12,30-")
		if err != nil || got != want {
			t.Errorf("ParseValor(%q) = %d, %v; quero %d", in, got, err, want)
		}
	}
}

func TestParseData(t *testing.T) {
	for in, want := range map[string]string{"03/11/2026": "2026-11-03", "2026-11-03": "2026-11-03", "3/1/26": "2026-01-03", "xx": ""} {
		if got := ParseData(in); got != want {
			t.Errorf("ParseData(%q) = %q; quero %q", in, got, want)
		}
	}
}

func TestLerOFX(t *testing.T) {
	e, err := Ler("extrato.ofx", []byte(ofxExemplo))
	if err != nil {
		t.Fatal(err)
	}
	if e.Banco != "Nubank" || e.Conta != "12345678" || len(e.Transacoes) != 5 {
		t.Fatalf("extrato inesperado: %+v", e)
	}
	if e.SaldoFinalCentavos == nil || *e.SaldoFinalCentavos != 326720 {
		t.Errorf("saldo final errado")
	}
	if e.Transacoes[1].ValorCentavos != -4290 || e.Transacoes[1].Chave != "id:a2" {
		t.Errorf("transação errada: %+v", e.Transacoes[1])
	}
	if e.MesPredominante() != "2026-03" {
		t.Errorf("mês errado: %s", e.MesPredominante())
	}
}

func TestLerCSVPontoEVirgula(t *testing.T) {
	csv := "Extrato conta corrente\nData;Histórico;Valor\n01/02/2026;PIX RECEBIDO JOAO;1.500,00\n02/02/2026;DROGASIL 123;-35,90\n"
	e, err := Ler("banco.csv", []byte(csv))
	if err != nil {
		t.Fatal(err)
	}
	if len(e.Transacoes) != 2 || e.Transacoes[0].ValorCentavos != 150000 || e.Transacoes[1].ValorCentavos != -3590 {
		t.Fatalf("csv errado: %+v", e.Transacoes)
	}
	if e.Transacoes[0].Chave == e.Transacoes[1].Chave || e.Transacoes[0].Chave[:2] != "h:" {
		t.Errorf("chaves por hash erradas")
	}
}

func TestInterpretarECategorizar(t *testing.T) {
	casos := []struct{ bruta, natureza, cat string }{
		{"Compra no débito - IFOOD *RESTAURANTE", "compra_debito", CatAlimentacao},
		{"Transferência enviada pelo Pix - UBER DO BRASIL TECNOLOGIA LTDA. - 17.895.646/0001-87 - ADYEN", "pix_enviado", CatTransporte},
		{"Transferência enviada pelo Pix - FULANO DE TAL - •••.111.222-•• - BCO X", "pix_enviado", CatTransferenc},
		{"Transferência enviada pelo Pix - PIX Marketplace - 10.573.521/0001-91 - MERCADO PAGO IP LTDA.", "pix_enviado", CatAvulsos},
		{"Pagamento de boleto efetuado - ENEL DISTRIBUICAO", "boleto", CatContas},
		{"Pagamento de fatura", "fatura", CatFatura},
		{"Compra no débito - TIMOTEO LANCHES", "compra_debito", CatAlimentacao},
	}
	for _, c := range casos {
		d := InterpretarDescricao(c.bruta)
		cat, _ := SugerirCategoria(d, c.bruta)
		if d.Natureza != c.natureza || cat != c.cat {
			t.Errorf("%q → natureza %s cat %s; quero %s / %s", c.bruta, d.Natureza, cat, c.natureza, c.cat)
		}
	}
	if d := InterpretarDescricao("Compra no débito - PAODAHORA"); d.Limpa != "Compra: Paodahora" {
		t.Errorf("descrição limpa: %q", d.Limpa)
	}
}

func novoBanco(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	db.AutoMigrate(&models.Expense{}, &models.Income{}, &models.CreditCardInvoice{}, &models.ExpenseCategory{},
		&models.StatementImport{}, &models.StatementTransaction{}, &models.StatementRule{})
	return db
}

func TestFluxoCompleto(t *testing.T) {
	db := novoBanco(t)

	// Conta de luz cadastrada como "a pagar" → deve ser vinculada e marcada como paga.
	luz := models.Expense{Descricao: "Conta de luz Enel", Categoria: CatContas, Quantidade: 1, ValorUnitarioCentavos: 18990,
		ValorTotalCentavos: 18990, MetodoCarteira: "Livre", DataVencimento: "2026-03-08", MesReferencia: "2026-03"}
	db.Create(&luz)

	imp, err := Importar(db, "extrato.ofx", []byte(ofxExemplo), "")
	if err != nil {
		t.Fatal(err)
	}
	porChave := map[string]models.StatementTransaction{}
	for _, l := range imp.Transacoes {
		porChave[l.Chave] = l
	}
	if l := porChave["id:a5"]; l.Acao != models.AcaoVincular || l.ExpenseID == nil || *l.ExpenseID != luz.ID {
		t.Errorf("conta de luz não vinculada: %+v", l)
	}
	if porChave["id:a3"].Acao != models.AcaoIgnorar || porChave["id:a4"].Acao != models.AcaoIgnorar {
		t.Errorf("ida e volta do pix deveria ser ignorada")
	}
	if l := porChave["id:a1"]; l.Acao != models.AcaoRenda || l.CarteiraRenda != "Salario" {
		t.Errorf("salário não reconhecido: %+v", l)
	}

	// Ensina uma regra: iFood vira Lazer.
	cat, acao := CatLazer, models.AcaoDespesa
	if _, err := AtualizarLinha(db, porChave["id:a2"].ID, AlteracaoLinha{Categoria: &cat, Acao: &acao, Lembrar: true}); err != nil {
		t.Fatal(err)
	}

	criados, err := Aplicar(db, imp.ID)
	if err != nil || criados != 2 {
		t.Fatalf("aplicar: criados=%d err=%v", criados, err)
	}
	db.First(&luz, luz.ID)
	if !luz.Quitada {
		t.Error("conta de luz deveria estar paga")
	}
	var n int64
	db.Model(&models.ExpenseCategory{}).Where("nome = ?", CatLazer).Count(&n)
	if n != 1 {
		t.Error("categoria usada deveria existir")
	}

	// Mesmo extrato em CSV: a1 e a2 já existem, só a6 é nova; regra não se aplica ao Uber.
	imp2, err := Importar(db, "NU_12345678_01MAR2026.csv", []byte(csvExemplo), "")
	if err != nil {
		t.Fatal(err)
	}
	if imp2.QtdDuplicadas != 2 || len(imp2.Transacoes) != 1 || imp2.Transacoes[0].Categoria != CatTransporte {
		t.Fatalf("deduplicação entre formatos falhou: dup=%d linhas=%+v", imp2.QtdDuplicadas, imp2.Transacoes)
	}

	// Regra aprendida vale para um iFood novo.
	ofx3 := `<OFX><BANKID>0260<ACCTID>1234567-8<STMTTRN><DTPOSTED>20260320<TRNAMT>-30.00<FITID>b1<MEMO>Compra no débito - IFOOD *RESTAURANTE</STMTTRN></BANKTRANLIST></OFX>`
	imp3, err := Importar(db, "x.ofx", []byte(ofx3), "")
	if err != nil {
		t.Fatal(err)
	}
	if imp3.Transacoes[0].Categoria != CatLazer {
		t.Errorf("regra não aplicada: %+v", imp3.Transacoes[0])
	}

	// Reimportar tudo de novo → nada novo.
	if _, err := Importar(db, "extrato.ofx", []byte(ofxExemplo), ""); err != ErrNadaNovo {
		t.Errorf("esperava ErrNadaNovo, veio %v", err)
	}

	// Desfazer: remove criados e volta a luz para a pagar.
	if err := Desfazer(db, imp.ID); err != nil {
		t.Fatal(err)
	}
	db.First(&luz, luz.ID)
	if luz.Quitada {
		t.Error("desfazer deveria voltar a conta para a pagar")
	}
	var despesas, rendas int64
	db.Model(&models.Expense{}).Count(&despesas)
	db.Model(&models.Income{}).Count(&rendas)
	if despesas != 1 || rendas != 0 {
		t.Errorf("desfazer deixou lançamentos: despesas=%d rendas=%d", despesas, rendas)
	}
}

func TestMesEscolhidoFiltraLinhas(t *testing.T) {
	db := novoBanco(t)
	csv := "Data,Valor,Identificador,Descrição\n" +
		"28/02/2026,-10.00,f1,Compra no débito - PADARIA EXEMPLO\n" +
		"02/03/2026,-20.00,m1,Compra no débito - PADARIA EXEMPLO\n" +
		"03/03/2026,-30.00,m2,Compra no débito - FARMACIA EXEMPLO\n"

	if _, err := Importar(db, "x.csv", []byte(csv), "2026-04"); err == nil {
		t.Fatal("esperava erro para mês sem movimentações")
	}

	imp, err := Importar(db, "x.csv", []byte(csv), "2026-03")
	if err != nil {
		t.Fatal(err)
	}
	if len(imp.Transacoes) != 2 || imp.QtdForaDoMes != 1 || imp.MesReferencia != "2026-03" {
		t.Fatalf("esperava 2 linhas de março e 1 fora do mês, veio %d/%d/%s", len(imp.Transacoes), imp.QtdForaDoMes, imp.MesReferencia)
	}

	// A linha de fevereiro continua disponível para o mês dela.
	fev, err := Importar(db, "x.csv", []byte(csv), "2026-02")
	if err != nil {
		t.Fatal(err)
	}
	if len(fev.Transacoes) != 1 || fev.Transacoes[0].ValorCentavos != -1000 {
		t.Fatalf("esperava só a linha de fevereiro, veio %+v", fev.Transacoes)
	}
}

func TestConciliacaoRendaJaRecebidaETotaisEfetivos(t *testing.T) {
	db := novoBanco(t)

	// Renda já marcada como recebida no mesmo dia: deve vincular sem duplicar.
	socio := models.Income{
		Descricao: "SOCIO TORCEDOR", ValorCentavos: 10000, Tipo: "Fixa",
		CategoriaCarteira: "Extra", DiaRecebimento: 17, MesReferencia: "2026-11", Recebido: true,
	}
	// Renda de vale (VA) no mesmo mês e valor: nunca deve vincular a crédito bancário.
	vale := models.Income{
		Descricao: "TICKET", ValorCentavos: 25000, Tipo: "Fixa",
		CategoriaCarteira: "VA", DiaRecebimento: 18, MesReferencia: "2026-11", Recebido: false,
	}
	// Renda já recebida em data distante (>1 dia): não deve vincular para não ocultar outro Pix.
	distante := models.Income{
		Descricao: "FREELA", ValorCentavos: 10000, Tipo: "Avulsa",
		CategoriaCarteira: "Extra", DiaRecebimento: 5, MesReferencia: "2026-11", Recebido: true,
	}
	db.Create(&socio)
	db.Create(&vale)
	db.Create(&distante)

	ofx := `OFXHEADER:100
DATA:OFXSGML
<OFX><BANKMSGSRSV1><STMTTRNRS><STMTRS>
<BANKACCTFROM><BANKID>0260<ACCTID>73203325-9</BANKACCTFROM>
<BANKTRANLIST>
<STMTTRN><TRNTYPE>CREDIT<DTPOSTED>20261117000000[-3:BRT]<TRNAMT>100.00<FITID>r1<MEMO>Transferência recebida pelo Pix - GLAUCO - •••.111.222-••</STMTTRN>
<STMTTRN><TRNTYPE>CREDIT<DTPOSTED>20261118000000[-3:BRT]<TRNAMT>250.00<FITID>r2<MEMO>Transferência recebida pelo Pix - PARENTE - •••.333.444-••</STMTTRN>
<STMTTRN><TRNTYPE>CREDIT<DTPOSTED>20261125000000[-3:BRT]<TRNAMT>100.00<FITID>r3<MEMO>Transferência recebida pelo Pix - OUTRO - •••.555.666-••</STMTTRN>
<STMTTRN><TRNTYPE>DEBIT<DTPOSTED>20261128000000[-3:BRT]<TRNAMT>-690.00<FITID>r4<MEMO>Aplicação RDB</STMTTRN>
<STMTTRN><TRNTYPE>CREDIT<DTPOSTED>20261129000000[-3:BRT]<TRNAMT>690.00<FITID>r5<MEMO>Resgate RDB</STMTTRN>
</BANKTRANLIST></STMTRS></STMTTRNRS></BANKMSGSRSV1></OFX>`

	imp, err := Importar(db, "nov.ofx", []byte(ofx), "")
	if err != nil {
		t.Fatal(err)
	}
	porChave := map[string]models.StatementTransaction{}
	for _, l := range imp.Transacoes {
		porChave[l.Chave] = l
	}

	if l := porChave["id:r1"]; l.Acao != models.AcaoVincular || l.IncomeID == nil || *l.IncomeID != socio.ID {
		t.Fatalf("r1 deveria vincular a SOCIO TORCEDOR (id=%d), veio %+v", socio.ID, l)
	}
	if l := porChave["id:r2"]; l.Acao != models.AcaoRenda || l.IncomeID != nil {
		t.Fatalf("r2 não deve vincular a vale VA, veio %+v", l)
	}
	if l := porChave["id:r3"]; l.Acao != models.AcaoRenda || l.IncomeID != nil {
		t.Fatalf("r3 em data distante não deve vincular a renda já recebida, veio %+v", l)
	}
	// TotalEntradas deve ignorar o Resgate RDB de 690,00 (fica 100 + 250 + 100 = 450,00) e TotalSaidas deve ignorar Aplicação RDB (0).
	if imp.TotalEntradas != 45000 || imp.TotalSaidas != 0 {
		t.Fatalf("totais efetivos errados: entradas=%d saidas=%d; quero 45000 e 0", imp.TotalEntradas, imp.TotalSaidas)
	}

	// Ao marcar r3 como ignorar na revisão, TotalEntradas do extrato deve cair para 350,00.
	ign := models.AcaoIgnorar
	if _, err := AtualizarLinha(db, porChave["id:r3"].ID, AlteracaoLinha{Acao: &ign}); err != nil {
		t.Fatal(err)
	}
	var atualizado models.StatementImport
	db.First(&atualizado, imp.ID)
	if atualizado.TotalEntradas != 35000 {
		t.Fatalf("total_entradas não recalculou ao ignorar linha: %d", atualizado.TotalEntradas)
	}

	// Aplicar não deve duplicar SOCIO TORCEDOR; apenas r2 cria nova renda.
	criados, err := Aplicar(db, imp.ID)
	if err != nil || criados != 1 {
		t.Fatalf("aplicar: criados=%d err=%v (esperava 1)", criados, err)
	}
	var totalRendas int64
	db.Model(&models.Income{}).Count(&totalRendas)
	if totalRendas != 4 {
		t.Fatalf("esperava 4 rendas no banco (3 iniciais + 1 nova), veio %d", totalRendas)
	}
}
