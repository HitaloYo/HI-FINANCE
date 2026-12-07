package statement

import (
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"hi-finance/internal/models"
)

// Dados inventados, no formato da fatura OFX do Nubank.
const faturaOFX = `OFXHEADER:100
DATA:OFXSGML
<OFX><SIGNONMSGSRSV1><SONRS><FI><ORG>NU PAGAMENTOS S.A.</ORG><FID>260</FID></FI></SONRS></SIGNONMSGSRSV1>
<CREDITCARDMSGSRSV1><CCSTMTTRNRS><CCSTMTRS><CURDEF>BRL<CCACCTFROM><ACCTID>aaaa-bbbb-cccc</ACCTID></CCACCTFROM>
<BANKTRANLIST><DTSTART>20260108000000[-3:BRT]</DTSTART><DTEND>20260208000000[-3:BRT]</DTEND>
<STMTTRN><TRNTYPE>CREDIT</TRNTYPE><DTPOSTED>20260112000000[-3:BRT]</DTPOSTED><TRNAMT>400.00</TRNAMT><FITID>p1</FITID><MEMO>Pagamento recebido</MEMO></STMTTRN>
<STMTTRN><TRNTYPE>DEBIT</TRNTYPE><DTPOSTED>20260113000000[-3:BRT]</DTPOSTED><TRNAMT>-20.00</TRNAMT><FITID>c1</FITID><MEMO>Uber - NuPay</MEMO></STMTTRN>
<STMTTRN><TRNTYPE>DEBIT</TRNTYPE><DTPOSTED>20260114000000[-3:BRT]</DTPOSTED><TRNAMT>-55.00</TRNAMT><FITID>c2</FITID><MEMO>Netflix.Com</MEMO></STMTTRN>
<STMTTRN><TRNTYPE>DEBIT</TRNTYPE><DTPOSTED>20260115000000[-3:BRT]</DTPOSTED><TRNAMT>-75.00</TRNAMT><FITID>c3</FITID><MEMO>Loja Exemplo - Parcela 2/6</MEMO></STMTTRN>
</BANKTRANLIST><LEDGERBAL><BALAMT>-150.00</BALAMT><DTASOF>20260208000000[-3:BRT]</DTASOF></LEDGERBAL>
</CCSTMTRS></CCSTMTTRNRS></CREDITCARDMSGSRSV1></OFX>`

const faturaCSV = "date,title,amount\n2026-02-10,Ifood Exemplo,30.00\n2026-02-11,Pagamento recebido,-150.00\n2026-02-12,Farmacia Exemplo,12.50\n"

func bancoArquivo(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "t.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	if err := db.AutoMigrate(&models.Expense{}, &models.Income{}, &models.CreditCard{}, &models.CreditCardInvoice{},
		&models.CreditCardInvoiceItem{}, &models.ExpenseCategory{}, &models.StatementImport{},
		&models.StatementTransaction{}, &models.StatementRule{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestLerFaturaOFX(t *testing.T) {
	if !EhFatura("Nubank_2026-02-15.ofx", []byte(faturaOFX)) || EhFatura("NU_123_01JAN2026_31JAN2026.ofx", []byte(ofxExemplo)) {
		t.Fatal("detecção de fatura x extrato errada")
	}
	f, err := LerFatura("Nubank_2026-02-15.ofx", []byte(faturaOFX))
	if err != nil {
		t.Fatal(err)
	}
	if f.Banco != "Nubank" || f.Conta != "aaaa-bbbb-cccc" || f.Vencimento != "2026-02-15" || f.Fechamento != "2026-02-08" {
		t.Fatalf("cabeçalho: %+v", f)
	}
	if f.TotalCentavos != 15000 || len(f.Itens) != 3 {
		t.Fatalf("total %d, itens %d (o pagamento recebido não pode entrar)", f.TotalCentavos, len(f.Itens))
	}
	if f.Itens[2].Descricao != "Loja Exemplo" || f.Itens[2].Parcela != "2/6" || f.Itens[2].ValorCentavos != 7500 {
		t.Fatalf("parcela: %+v", f.Itens[2])
	}
}

func TestLerFaturaCSV(t *testing.T) {
	if !EhFatura("fatura.csv", []byte(faturaCSV)) {
		t.Fatal("CSV de fatura não detectado")
	}
	f, err := LerFatura("Nubank_2026-03-15.csv", []byte(faturaCSV))
	if err != nil {
		t.Fatal(err)
	}
	if f.TotalCentavos != 4250 || len(f.Itens) != 2 || f.Vencimento != "2026-03-15" {
		t.Fatalf("fatura CSV: total %d itens %d venc %s", f.TotalCentavos, len(f.Itens), f.Vencimento)
	}
}

func TestLoteFaturaEExtrato(t *testing.T) {
	db := bancoArquivo(t)

	// Extrato de fevereiro com o pagamento da fatura (150,00) e uma compra no débito.
	extrato := `<OFX><BANKID>0260<ACCTID>999-1
<STMTTRN><DTPOSTED>20260214<TRNAMT>-150.00<FITID>e1<MEMO>Pagamento de fatura</STMTTRN>
<STMTTRN><DTPOSTED>20260216<TRNAMT>-9.90<FITID>e2<MEMO>Compra no débito - PADARIA EXEMPLO</STMTTRN>
</BANKTRANLIST></OFX>`

	// Ordem invertida de propósito: a fatura precisa ser processada antes.
	res := ImportarLote(db, []ArquivoLote{
		{Nome: "NU_999_01FEV2026_28FEV2026.ofx", Dados: []byte(extrato)},
		{Nome: "Nubank_2026-02-15.ofx", Dados: []byte(faturaOFX)},
	}, true)
	if len(res) != 2 || res[0].Tipo != "fatura" || res[0].Status != "importada" || res[1].Status != "aplicado" {
		t.Fatalf("resultado do lote: %+v", res)
	}

	var cartao models.CreditCard
	db.First(&cartao)
	if cartao.Nome != "Nubank" || cartao.ContaArquivo != "aaaa-bbbb-cccc" || cartao.DiaVencimento != 15 || cartao.DiaFechamento != 8 {
		t.Fatalf("cartão criado: %+v", cartao)
	}
	var inv models.CreditCardInvoice
	db.Preload("Itens").First(&inv)
	if inv.MesReferencia != "2026-02" || inv.ValorCentavos != 15000 || !inv.Paga || len(inv.Itens) != 3 || inv.ExpenseID == nil {
		t.Fatalf("fatura: %+v", inv)
	}
	cats := map[string]string{}
	for _, it := range inv.Itens {
		cats[it.Descricao] = it.Categoria
	}
	if cats["Uber - NuPay"] != CatTransporte || cats["Netflix.Com"] != CatAssinaturas {
		t.Fatalf("categorias das compras: %v", cats)
	}

	// O pagamento no extrato foi ligado à despesa da fatura, sem criar gasto novo.
	var linhaPag models.StatementTransaction
	db.Where("chave = ?", "id:e1").First(&linhaPag)
	if linhaPag.Acao != models.AcaoVincular || linhaPag.ExpenseID == nil || *linhaPag.ExpenseID != *inv.ExpenseID {
		t.Fatalf("pagamento da fatura: %+v", linhaPag)
	}
	var n int64
	db.Model(&models.Expense{}).Count(&n)
	if n != 2 { // fatura + padaria
		t.Fatalf("esperava 2 despesas, há %d", n)
	}

	// Reimportar a fatura atualiza, não duplica.
	res2 := ImportarLote(db, []ArquivoLote{{Nome: "Nubank_2026-02-15.ofx", Dados: []byte(faturaOFX)}}, true)
	db.Model(&models.CreditCardInvoiceItem{}).Count(&n)
	if res2[0].Status != "atualizada" || n != 3 {
		t.Fatalf("reimportação: %+v, itens %d", res2, n)
	}
}

func TestFaturaFuturaFicaAberta(t *testing.T) {
	db := bancoArquivo(t)
	r, err := ImportarFatura(db, "Nubank_2099-01-15.ofx", []byte(faturaOFX))
	if err != nil {
		t.Fatal(err)
	}
	var exp models.Expense
	db.First(&exp, *r.Fatura.ExpenseID)
	if r.Fatura.Paga || exp.Quitada || exp.MesReferencia != "2099-01" || exp.Categoria != CatFatura {
		t.Fatalf("fatura futura deveria ficar aberta: %+v / %+v", r.Fatura, exp)
	}
}

func TestFaturaDepoisDoExtratoReaproveitaPagamento(t *testing.T) {
	db := bancoArquivo(t)
	extrato := `<OFX><BANKID>0260<ACCTID>999-1
<STMTTRN><DTPOSTED>20260214<TRNAMT>-150.00<FITID>e1<MEMO>Pagamento de fatura</STMTTRN>
</BANKTRANLIST></OFX>`
	ImportarLote(db, []ArquivoLote{{Nome: "NU_999_01FEV2026_28FEV2026.ofx", Dados: []byte(extrato)}}, true)
	ImportarLote(db, []ArquivoLote{{Nome: "Nubank_2026-02-15.ofx", Dados: []byte(faturaOFX)}}, true)
	var n int64
	db.Model(&models.Expense{}).Count(&n)
	if n != 1 {
		t.Fatalf("o pagamento lançado pelo extrato deveria virar a despesa da fatura; há %d despesas", n)
	}
}
