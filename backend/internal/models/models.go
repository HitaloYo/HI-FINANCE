package models

import (
	"time"
)

// Profile representa a entidade de perfil do candidato/profissional no Talent Hub.
type Profile struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	NomeCompleto string    `gorm:"size:255;not null" json:"nomeCompleto"`
	Email        string    `gorm:"size:255;not null" json:"email"`
	Telefone     string    `gorm:"size:50" json:"telefone"`
	LinkedIn     string    `gorm:"size:255" json:"linkedIn"`
	GitHub       string    `gorm:"size:255" json:"gitHub"`
	Cidade       string    `gorm:"size:100" json:"cidade"`
	FotoURL      string    `gorm:"size:255" json:"fotoUrl"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`

	Resumes []Resume `gorm:"foreignKey:ProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"resumes,omitempty"`
}

// Resume representa um currículo pertencente a um Profile.
type Resume struct {
	ID                 uint         `gorm:"primaryKey" json:"id"`
	ProfileID          uint         `gorm:"not null;index" json:"profileId"`
	TituloCurriculo    string       `gorm:"size:255;not null" json:"tituloCurriculo"`
	ResumoProfissional string       `gorm:"type:text" json:"resumoProfissional"`
	CreatedAt          time.Time    `json:"createdAt"`
	UpdatedAt          time.Time    `json:"updatedAt"`
	Profile            *Profile     `gorm:"foreignKey:ProfileID" json:"profile,omitempty"`
	Educations         []Education  `gorm:"foreignKey:ResumeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"educations"`
	Experiences        []Experience `gorm:"foreignKey:ResumeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"experiences"`
	Skills             []Skill      `gorm:"foreignKey:ResumeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"skills"`
}

// Education representa um item de formação escolar/acadêmica.
type Education struct {
	ID                      uint   `gorm:"primaryKey" json:"id"`
	ResumeID                uint   `gorm:"not null;index" json:"resumeId"`
	Instituicao             string `gorm:"size:255;not null" json:"instituicao"`
	Curso                   string `gorm:"size:255;not null" json:"curso"`
	Nivel                   string `gorm:"size:50;not null" json:"nivel"` // Tecnico | Superior | PosGraduacao
	DataInicio              string `gorm:"size:20" json:"dataInicio"`
	DataConclusaoOuPrevisao string `gorm:"size:20" json:"dataConclusaoOuPrevisao"`
	EmAndamento             bool   `gorm:"default:false" json:"emAndamento"`
}

// Experience representa uma experiência profissional.
type Experience struct {
	ID                  uint   `gorm:"primaryKey" json:"id"`
	ResumeID            uint   `gorm:"not null;index" json:"resumeId"`
	Empresa             string `gorm:"size:255;not null" json:"empresa"`
	Cargo               string `gorm:"size:255;not null" json:"cargo"`
	DataInicio          string `gorm:"size:20" json:"dataInicio"`
	DataFim             string `gorm:"size:20" json:"dataFim"`
	Atual               bool   `gorm:"default:false" json:"atual"`
	DescricaoAtividades string `gorm:"type:text" json:"descricaoAtividades"`
}

// Skill representa uma habilidade técnica ou interpessoal.
type Skill struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	ResumeID uint   `gorm:"not null;index" json:"resumeId"`
	Nome     string `gorm:"size:100;not null" json:"nome"`
	Tipo     string `gorm:"size:50;not null" json:"tipo"`  // HardSkill | SoftSkill
	Nivel    string `gorm:"size:50;not null" json:"nivel"` // Basico | Intermediario | Avancado
}

// Income representa uma entrada financeira.
type Income struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	Descricao         string    `gorm:"size:255;not null" json:"descricao"`
	ValorCentavos     int64     `gorm:"not null" json:"valorCentavos"`
	Tipo              string    `gorm:"size:50;not null" json:"tipo"`               // Fixa | Avulsa
	CategoriaCarteira string    `gorm:"size:50;not null" json:"categoriaCarteira"`  // Salario | VA | VR | VT | Extra
	DiaRecebimento    int       `gorm:"not null" json:"diaRecebimento"`             // 1-31
	MesReferencia     string    `gorm:"size:7;not null;index" json:"mesReferencia"` // YYYY-MM
	Recebido          bool      `gorm:"default:false" json:"recebido"`
	OrigemID          *uint     `gorm:"index" json:"origemId"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

// Expense representa uma despesa financeira.
type Expense struct {
	ID                    uint      `gorm:"primaryKey" json:"id"`
	Descricao             string    `gorm:"size:255;not null" json:"descricao"`
	Categoria             string    `gorm:"size:50;not null" json:"categoria"` // ContaMes | CompraItem | AssinaturaFixa
	Quantidade            int       `gorm:"default:1;not null" json:"quantidade"`
	ValorUnitarioCentavos int64     `gorm:"not null" json:"valorUnitarioCentavos"`
	ValorTotalCentavos    int64     `gorm:"not null" json:"valorTotalCentavos"`         // Quantidade x ValorUnitario
	MetodoCarteira        string    `gorm:"size:50;not null" json:"metodoCarteira"`     // Livre | VA | VR | VT
	DataVencimento        string    `gorm:"size:10;not null" json:"dataVencimento"`     // YYYY-MM-DD
	MesReferencia         string    `gorm:"size:7;not null;index" json:"mesReferencia"` // YYYY-MM
	Quitada               bool      `gorm:"default:false" json:"quitada"`
	RecorrenteMensal      bool      `gorm:"default:false" json:"recorrenteMensal"`
	OrigemID              *uint     `gorm:"index" json:"origemId"`
	ReceiptURL            string    `gorm:"size:255" json:"receiptUrl,omitempty"`
	InstallmentGroupID    string    `gorm:"size:64;index" json:"installmentGroupId,omitempty"`
	CurrentInstallment    int       `gorm:"default:1;not null" json:"currentInstallment"`
	TotalInstallments     int       `gorm:"default:1;not null" json:"totalInstallments"`
	TransactionID         *uint     `gorm:"index" json:"transactionId,omitempty"`
	CreatedAt             time.Time `json:"createdAt"`
	UpdatedAt             time.Time `json:"updatedAt"`
}

// FuturePurchase representa uma meta ou compra planejada.
type FuturePurchase struct {
	ID                         uint          `gorm:"primaryKey" json:"id"`
	ItemDesejado               string        `gorm:"size:255;not null" json:"itemDesejado"`
	CustoTotalEstimadoCentavos int64         `gorm:"not null" json:"custoTotalEstimadoCentavos"`
	ValorJaReservadoCentavos   int64         `gorm:"default:0;not null" json:"valorJaReservadoCentavos"`
	PrazoDesejado              string        `gorm:"size:7" json:"prazoDesejado"`        // YYYY-MM
	Prioridade                 string        `gorm:"size:20;not null" json:"prioridade"` // Alta | Media | Baixa
	CreatedAt                  time.Time     `json:"createdAt"`
	UpdatedAt                  time.Time     `json:"updatedAt"`
	Deposits                   []GoalDeposit `gorm:"foreignKey:FuturePurchaseID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"deposits,omitempty"`
}

// GoalDeposit armazena o registro mensal de aportes e recalculo para uma meta/reserva.
type GoalDeposit struct {
	ID                    uint      `gorm:"primaryKey" json:"id"`
	FuturePurchaseID      uint      `gorm:"not null;index" json:"futurePurchaseId"`
	MesReferencia         string    `gorm:"size:7;not null;index" json:"mesReferencia"` // YYYY-MM
	MetaSugeridaCentavos  int64     `gorm:"default:0;not null" json:"metaSugeridaCentavos"`
	ValorAportadoCentavos int64     `gorm:"default:0;not null" json:"valorAportadoCentavos"`
	ExpenseID             *uint     `gorm:"index" json:"expenseId"`
	CreatedAt             time.Time `json:"createdAt"`
	UpdatedAt             time.Time `json:"updatedAt"`
}

// CreditCard representa um cartão de crédito cadastrado pelo usuário.
type CreditCard struct {
	ID             uint                `gorm:"primaryKey" json:"id"`
	Nome           string              `gorm:"size:100;not null" json:"nome"`
	Bandeira       string              `gorm:"size:50" json:"bandeira"`
	UltimosDigitos string              `gorm:"size:4" json:"ultimosDigitos"`
	LimiteCentavos int64               `gorm:"default:0;not null" json:"limiteCentavos"`
	DiaFechamento  int                 `gorm:"not null" json:"diaFechamento"` // 1-31
	DiaVencimento  int                 `gorm:"not null" json:"diaVencimento"` // 1-31
	CorHex         string              `gorm:"size:20;default:'#030d4f'" json:"corHex"`
	ContaArquivo   string              `gorm:"size:100;index" json:"contaArquivo"` // conta do cartão nos arquivos de fatura (ACCTID do OFX)
	CreatedAt      time.Time           `json:"createdAt"`
	UpdatedAt      time.Time           `json:"updatedAt"`
	Invoices       []CreditCardInvoice `gorm:"foreignKey:CardID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"invoices,omitempty"`
}

// CreditCardInvoice representa a fatura de um cartão em um mês de referência.
type CreditCardInvoice struct {
	ID             uint                    `gorm:"primaryKey" json:"id"`
	CardID         uint                    `gorm:"not null;index" json:"cardId"`
	Card           *CreditCard             `gorm:"foreignKey:CardID" json:"card,omitempty"`
	MesReferencia  string                  `gorm:"size:7;not null;index" json:"mesReferencia"` // YYYY-MM
	ValorCentavos  int64                   `gorm:"not null" json:"valorCentavos"`
	DataFechamento string                  `gorm:"size:10;not null" json:"dataFechamento"` // YYYY-MM-DD
	DataVencimento string                  `gorm:"size:10;not null" json:"dataVencimento"` // YYYY-MM-DD
	Paga           bool                    `gorm:"default:false" json:"paga"`
	Observacao     string                  `gorm:"size:255" json:"observacao"`
	ExpenseID      *uint                   `gorm:"index" json:"expenseId"`
	NomeArquivo    string                  `gorm:"size:255" json:"nomeArquivo"` // preenchido quando a fatura veio de um arquivo
	QtdItens       int                     `gorm:"default:0;not null" json:"qtdItens"`
	CreatedAt      time.Time               `json:"createdAt"`
	UpdatedAt      time.Time               `json:"updatedAt"`
	Itens          []CreditCardInvoiceItem `gorm:"foreignKey:InvoiceID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"itens,omitempty"`
}

// CreditCardInvoiceItem é uma compra (ou crédito) dentro de uma fatura importada.
// Valor positivo = compra; negativo = estorno/crédito. Pagamentos da fatura anterior não entram.
type CreditCardInvoiceItem struct {
	ID            uint   `gorm:"primaryKey" json:"id"`
	InvoiceID     uint   `gorm:"not null;index" json:"invoiceId"`
	Data          string `gorm:"size:10;not null" json:"data"`
	Descricao     string `gorm:"size:255;not null" json:"descricao"`
	Parcela       string `gorm:"size:20" json:"parcela"` // ex.: "5/12"
	ValorCentavos int64  `gorm:"not null" json:"valorCentavos"`
	Categoria     string `gorm:"size:100" json:"categoria"`
}

// FinanceConfig armazena as preferências de módulos, carteiras ativas e metas de saúde financeira.
type FinanceConfig struct {
	ID                       uint      `gorm:"primaryKey" json:"id"`
	AtivaVA                  bool      `gorm:"default:true" json:"ativaVA"`
	AtivaVR                  bool      `gorm:"default:true" json:"ativaVR"`
	AtivaVT                  bool      `gorm:"default:true" json:"ativaVT"`
	MetaPoupancaPercentual   int       `gorm:"default:20;not null" json:"metaPoupancaPercentual"`
	SaldoMinimoCaixaCentavos int64     `gorm:"default:0;not null" json:"saldoMinimoCaixaCentavos"`
	CreatedAt                time.Time `json:"createdAt"`
	UpdatedAt                time.Time `json:"updatedAt"`
}

// ExpenseCategory representa uma categoria de despesa personalizável com cor no gráfico.
type ExpenseCategory struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nome      string    `gorm:"size:100;not null;uniqueIndex" json:"nome"`
	CorHex    string    `gorm:"size:20;not null;default:'#030d4f'" json:"corHex"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
