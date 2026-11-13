package statement

import (
	"errors"
	"sort"

	"gorm.io/gorm"
)

// ArquivoLote é um arquivo enviado na importação em lote.
type ArquivoLote struct {
	Nome  string
	Dados []byte
}

// ResultadoLote resume o que aconteceu com cada arquivo.
type ResultadoLote struct {
	Arquivo       string `json:"arquivo"`
	Tipo          string `json:"tipo"`   // extrato | fatura
	Status        string `json:"status"` // revisao | aplicado | atualizada | importada | repetido | erro
	Mes           string `json:"mes"`
	Mensagem      string `json:"mensagem"`
	Quantidade    int    `json:"quantidade"`
	ValorCentavos int64  `json:"valorCentavos"`
	ImportID      *uint  `json:"importId,omitempty"`
	InvoiceID     *uint  `json:"invoiceId,omitempty"`
	CardID        *uint  `json:"cardId,omitempty"`
}

// ImportarLote importa vários arquivos; cada um vai para o mês dele.
// Faturas entram primeiro, para que o pagamento delas no extrato seja reconhecido.
// Com aplicar=true, as sugestões dos extratos são lançadas sem revisão (dá para desfazer).
func ImportarLote(db *gorm.DB, arquivos []ArquivoLote, aplicar bool) []ResultadoLote {
	var faturas, extratos []ArquivoLote
	for _, a := range arquivos {
		if EhFatura(a.Nome, a.Dados) {
			faturas = append(faturas, a)
		} else {
			extratos = append(extratos, a)
		}
	}
	sort.SliceStable(faturas, func(i, j int) bool { return faturas[i].Nome < faturas[j].Nome })

	res := make([]ResultadoLote, 0, len(arquivos))
	for _, a := range faturas {
		r := ResultadoLote{Arquivo: a.Nome, Tipo: "fatura"}
		f, err := ImportarFatura(db, a.Nome, a.Dados)
		if err != nil {
			r.Status, r.Mensagem = "erro", err.Error()
		} else {
			r.Status = "importada"
			if f.Atualizada {
				r.Status = "atualizada"
			}
			r.Mes = f.Fatura.MesReferencia
			r.Quantidade = len(f.Fatura.Itens)
			r.ValorCentavos = f.Fatura.ValorCentavos
			r.InvoiceID, r.CardID = &f.Fatura.ID, &f.Cartao.ID
			r.Mensagem = "Cartão " + f.Cartao.Nome
			if f.CartaoCriado {
				r.Mensagem += " (cadastrado agora)"
			}
			if f.Fatura.Paga {
				r.Mensagem += " · paga"
			} else {
				r.Mensagem += " · em aberto"
			}
		}
		res = append(res, r)
	}

	for _, a := range extratos {
		r := ResultadoLote{Arquivo: a.Nome, Tipo: "extrato"}
		imp, err := Importar(db, a.Nome, a.Dados, "")
		switch {
		case errors.Is(err, ErrNadaNovo):
			r.Status, r.Mensagem = "repetido", "Tudo neste arquivo já tinha sido importado"
		case err != nil:
			r.Status, r.Mensagem = "erro", err.Error()
		default:
			r.Status, r.Mes, r.ImportID = "revisao", imp.MesReferencia, &imp.ID
			r.Quantidade = len(imp.Transacoes)
			r.ValorCentavos = imp.TotalEntradas - imp.TotalSaidas
			if aplicar {
				if _, err := Aplicar(db, imp.ID); err != nil {
					r.Mensagem = "Ficou para revisão: " + err.Error()
				} else {
					r.Status = "aplicado"
				}
			}
		}
		res = append(res, r)
	}

	sort.SliceStable(res, func(i, j int) bool {
		if res[i].Mes != res[j].Mes {
			return res[i].Mes < res[j].Mes
		}
		return res[i].Tipo > res[j].Tipo // fatura antes de extrato no mesmo mês
	})
	return res
}
