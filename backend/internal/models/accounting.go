package models

import (
	"time"
)

// AccountType define as naturezas contábeis clássicas do plano de contas.
type AccountType string

const (
	AccountTypeAsset     AccountType = "ASSET"     // Ativo (Ex: Carteira Livre, Contas a Receber)
	AccountTypeLiability AccountType = "LIABILITY" // Passivo (Ex: Faturas a Pagar)
	AccountTypeExpense   AccountType = "EXPENSE"   // Despesa (Ex: Alimentação, Lazer)
	AccountTypeRevenue   AccountType = "REVENUE"   // Receita (Ex: Salário, Reembolsos)
)

// Account representa uma conta contábil no plano de contas dinâmico.
type Account struct {
	ID              uint        `gorm:"primaryKey" json:"id"`
	Codigo          string      `gorm:"size:50;not null;uniqueIndex" json:"codigo"`
	Nome            string      `gorm:"size:150;not null" json:"nome"`
	Tipo            AccountType `gorm:"size:20;not null;index" json:"tipo"`
	PessoaAssociada string      `gorm:"size:100;index" json:"pessoaAssociada,omitempty"` // Nome do amigo/terceiro se for conta devedora
	SaldoCentavos   int64       `gorm:"default:0;not null" json:"saldoCentavos"`
	Ativa           bool        `gorm:"default:true;not null" json:"ativa"`
	CreatedAt       time.Time   `json:"createdAt"`
	UpdatedAt       time.Time   `json:"updatedAt"`
}

// AccountingTransaction representa o cabeçalho de um lançamento contábil em partidas dobradas.
type AccountingTransaction struct {
	ID                  uint              `gorm:"primaryKey" json:"id"`
	Descricao           string            `gorm:"size:255;not null" json:"descricao"`
	DataTransacao       string            `gorm:"size:10;not null;index" json:"dataTransacao"` // YYYY-MM-DD
	MesReferencia       string            `gorm:"size:7;not null;index" json:"mesReferencia"`  // YYYY-MM
	ReceiptURL          string            `gorm:"size:255" json:"receiptUrl,omitempty"`
	InstallmentGroupID  string            `gorm:"size:64;index" json:"installmentGroupId,omitempty"`
	CurrentInstallment  int               `gorm:"default:1;not null" json:"currentInstallment"`
	TotalInstallments   int               `gorm:"default:1;not null" json:"totalInstallments"`
	ValorTotalCentavos  int64             `gorm:"not null" json:"valorTotalCentavos"`
	OrigemCarteira      string            `gorm:"size:50" json:"origemCarteira,omitempty"`
	CreditCardID        *uint             `gorm:"index" json:"creditCardId,omitempty"`
	CreatedAt           time.Time         `json:"createdAt"`
	UpdatedAt           time.Time         `json:"updatedAt"`
	Entries             []AccountingEntry `gorm:"foreignKey:TransactionID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"entries,omitempty"`
}

// EntryType define a perna contábil: Débito ou Crédito.
type EntryType string

const (
	EntryTypeDebit  EntryType = "DEBIT"  // Débito (Aumento de Ativo ou Despesa)
	EntryTypeCredit EntryType = "CREDIT" // Crédito (Aumento de Passivo/Receita ou Redução de Ativo)
)

// AccountingEntry representa uma perna contábil dentro de uma transação de partidas dobradas.
type AccountingEntry struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	TransactionID uint      `gorm:"not null;index" json:"transactionId"`
	AccountID     uint      `gorm:"not null;index" json:"accountId"`
	Account       *Account  `gorm:"foreignKey:AccountID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"account,omitempty"`
	Tipo          EntryType `gorm:"size:10;not null" json:"tipo"`
	ValorCentavos int64     `gorm:"not null" json:"valorCentavos"`
	Historico     string    `gorm:"size:255" json:"historico,omitempty"`
	PessoaNome    string    `gorm:"size:100;index" json:"pessoaNome,omitempty"` // Se refere a rateio com terceiro
	CreatedAt     time.Time `json:"createdAt"`
}
