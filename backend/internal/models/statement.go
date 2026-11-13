package models

import "time"

// StatementImport registra um extrato bancário importado (OFX ou CSV).
// O conteúdo original fica salvo no banco para auditoria e reprocessamento.
type StatementImport struct {
	ID                 uint                   `gorm:"primaryKey" json:"id"`
	Banco              string                 `gorm:"size:100" json:"banco"`
	Conta              string                 `gorm:"size:50;index" json:"conta"`
	Formato            string                 `gorm:"size:10;not null" json:"formato"` // ofx | csv
	NomeArquivo        string                 `gorm:"size:255;not null" json:"nomeArquivo"`
	MesReferencia      string                 `gorm:"size:7;not null;index" json:"mesReferencia"` // YYYY-MM
	PeriodoInicio      string                 `gorm:"size:10" json:"periodoInicio"`
	PeriodoFim         string                 `gorm:"size:10" json:"periodoFim"`
	SaldoFinalCentavos *int64                 `json:"saldoFinalCentavos"`
	TotalEntradas      int64                  `gorm:"default:0;not null" json:"totalEntradasCentavos"`
	TotalSaidas        int64                  `gorm:"default:0;not null" json:"totalSaidasCentavos"`
	QtdDuplicadas      int                    `gorm:"default:0;not null" json:"qtdDuplicadas"`
	QtdForaDoMes       int                    `gorm:"default:0;not null" json:"qtdForaDoMes"`           // linhas de outros meses deixadas de fora
	Status             string                 `gorm:"size:20;not null;default:'revisao'" json:"status"` // revisao | aplicado
	ConteudoOriginal   string                 `gorm:"type:text" json:"-"`
	CreatedAt          time.Time              `json:"createdAt"`
	UpdatedAt          time.Time              `json:"updatedAt"`
	Transacoes         []StatementTransaction `gorm:"foreignKey:ImportID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"transacoes,omitempty"`
}

// Ações possíveis para uma linha do extrato.
const (
	AcaoDespesa  = "despesa"  // cria uma despesa já paga
	AcaoRenda    = "renda"    // cria uma renda já recebida
	AcaoVincular = "vincular" // marca uma conta/renda já cadastrada como paga/recebida
	AcaoIgnorar  = "ignorar"  // não lança nada
)

// Status de uma linha do extrato.
const (
	StatusLinhaPendente = "pendente"
	StatusLinhaAplicada = "aplicada"
	StatusLinhaIgnorada = "ignorada"
)

// StatementTransaction é uma linha do extrato, com a sugestão de lançamento.
type StatementTransaction struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	ImportID          uint      `gorm:"not null;index" json:"importId"`
	Conta             string    `gorm:"size:50;not null;uniqueIndex:idx_stmt_conta_chave" json:"conta"`
	Chave             string    `gorm:"size:120;not null;uniqueIndex:idx_stmt_conta_chave" json:"chave"` // FITID ou hash, usada contra duplicidade
	Data              string    `gorm:"size:10;not null;index" json:"data"`                              // YYYY-MM-DD
	ValorCentavos     int64     `gorm:"not null" json:"valorCentavos"`                                   // negativo = saída
	DescricaoOriginal string    `gorm:"size:500;not null" json:"descricaoOriginal"`
	Descricao         string    `gorm:"size:255;not null" json:"descricao"` // editável
	Natureza          string    `gorm:"size:40" json:"natureza"`
	Contraparte       string    `gorm:"size:255" json:"contraparte"`
	Categoria         string    `gorm:"size:100" json:"categoria"`
	CarteiraRenda     string    `gorm:"size:20" json:"carteiraRenda"` // Salario | Extra | VA | VR | VT
	Acao              string    `gorm:"size:20;not null" json:"acao"`
	Motivo            string    `gorm:"size:255" json:"motivo"` // por que a sugestão foi feita
	Status            string    `gorm:"size:20;not null;index" json:"status"`
	ExpenseID         *uint     `gorm:"index" json:"expenseId"`
	IncomeID          *uint     `gorm:"index" json:"incomeId"`
	Criado            bool      `gorm:"default:false;not null" json:"criado"` // true quando o lançamento foi criado pelo extrato (desfazer apaga)
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

// StatementRule guarda o que o usuário ensinou na revisão: para esta contraparte,
// use esta categoria/ação nas próximas importações.
type StatementRule struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Padrao    string    `gorm:"size:255;not null;uniqueIndex" json:"padrao"` // contraparte normalizada
	Categoria string    `gorm:"size:100" json:"categoria"`
	Acao      string    `gorm:"size:20" json:"acao"`
	Carteira  string    `gorm:"size:20" json:"carteira"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
