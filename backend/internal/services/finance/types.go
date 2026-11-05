package finance

import "rh-digital/internal/models"

type CategoriaGasto struct {
	Categoria  string           `json:"categoria"`
	Total      int64            `json:"total"`
	Percentual float64          `json:"percentual"`
	Carteiras  map[string]int64 `json:"carteiras,omitempty"`
}

type RendaProgresso struct {
	ID                uint    `json:"id"`
	Descricao         string  `json:"descricao"`
	CategoriaCarteira string  `json:"categoriaCarteira"`
	Tipo              string  `json:"tipo"`
	DiaRecebimento    int     `json:"diaRecebimento"`
	Previsto          int64   `json:"previsto"`
	Recebido          int64   `json:"recebido"`
	Percentual        float64 `json:"percentual"`
	RecebidoBool      bool    `json:"recebidoBool"`
}

type TransacaoItem struct {
	ID              uint   `json:"id"`
	Tipo            string `json:"tipo"` // "renda" ou "despesa"
	Descricao       string `json:"descricao"`
	ValorCentavos   int64  `json:"valorCentavos"`
	Carteira        string `json:"carteira"`
	Data            string `json:"data"` // YYYY-MM-DD
	StatusConcluido bool   `json:"statusConcluido"`
}

type CompraFuturaViabilidade struct {
	models.FuturePurchase
	Faltante                 int64   `json:"faltante"`
	MesesRestantes           int     `json:"mesesRestantes"`
	SemPrazo                 bool    `json:"semPrazo"`
	PoupancaMensalNecessaria int64   `json:"poupancaMensalNecessaria"`
	CabeNoBolso              bool    `json:"cabeNoBolso"`
	PercentualReservado      float64 `json:"percentualReservado"`
}

type SummaryResponse struct {
	MesReferencia       string                    `json:"mesReferencia"`
	SaldoLivre          int64                     `json:"saldoLivre"`
	SaldoVA             int64                     `json:"saldoVA"`
	SaldoVR             int64                     `json:"saldoVR"`
	SaldoVT             int64                     `json:"saldoVT"`
	SaldoProjetadoLivre int64                     `json:"saldoProjetadoLivre"`
	SobraMensalLivre    int64                     `json:"sobraMensalLivre"`
	TotalDespesasMes    int64                     `json:"totalDespesasMes"`
	TotalDespesasLivre  int64                     `json:"totalDespesasLivre"`
	GastosPorCategoria  []CategoriaGasto          `json:"gastosPorCategoria"`
	Rendas              []RendaProgresso          `json:"rendas"`
	Transacoes          []TransacaoItem           `json:"transacoes"`
	ContasPendentes     []models.Expense          `json:"contasPendentes"`
	Despesas            []models.Expense          `json:"despesas"`
	ComprasFuturas      []CompraFuturaViabilidade `json:"comprasFuturas"`
	TotalReservado      int64                     `json:"totalReservado"`
}
