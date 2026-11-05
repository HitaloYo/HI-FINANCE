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
	Tipo     string `gorm:"size:50;not null" json:"tipo"`   // HardSkill | SoftSkill
	Nivel    string `gorm:"size:50;not null" json:"nivel"`  // Basico | Intermediario | Avancado
}

// Income representa uma entrada financeira.
type Income struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	Descricao         string    `gorm:"size:255;not null" json:"descricao"`
	ValorCentavos     int64     `gorm:"not null" json:"valorCentavos"`
	Tipo              string    `gorm:"size:50;not null" json:"tipo"`              // Fixa | Avulsa
	CategoriaCarteira string    `gorm:"size:50;not null" json:"categoriaCarteira"` // Salario | VA | VR | VT | Extra
	DiaRecebimento    int       `gorm:"not null" json:"diaRecebimento"`            // 1-31
	MesReferencia     string    `gorm:"size:7;not null;index" json:"mesReferencia"` // YYYY-MM
	Recebido          bool      `gorm:"default:false" json:"recebido"`
	OrigemID          *uint     `gorm:"index" json:"origemId"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

// Expense representa uma despesa financeira.
type Expense struct {
	ID                   uint      `gorm:"primaryKey" json:"id"`
	Descricao            string    `gorm:"size:255;not null" json:"descricao"`
	Categoria            string    `gorm:"size:50;not null" json:"categoria"` // ContaMes | CompraItem | AssinaturaFixa
	Quantidade           int       `gorm:"default:1;not null" json:"quantidade"`
	ValorUnitarioCentavos int64     `gorm:"not null" json:"valorUnitarioCentavos"`
	ValorTotalCentavos   int64     `gorm:"not null" json:"valorTotalCentavos"` // Quantidade x ValorUnitario
	MetodoCarteira       string    `gorm:"size:50;not null" json:"metodoCarteira"` // Livre | VA | VR | VT
	DataVencimento       string    `gorm:"size:10;not null" json:"dataVencimento"` // YYYY-MM-DD
	MesReferencia        string    `gorm:"size:7;not null;index" json:"mesReferencia"` // YYYY-MM
	Quitada              bool      `gorm:"default:false" json:"quitada"`
	RecorrenteMensal     bool      `gorm:"default:false" json:"recorrenteMensal"`
	OrigemID             *uint     `gorm:"index" json:"origemId"`
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"updatedAt"`
}

// FuturePurchase representa uma meta ou compra planejada.
type FuturePurchase struct {
	ID                         uint      `gorm:"primaryKey" json:"id"`
	ItemDesejado               string    `gorm:"size:255;not null" json:"itemDesejado"`
	CustoTotalEstimadoCentavos int64     `gorm:"not null" json:"custoTotalEstimadoCentavos"`
	ValorJaReservadoCentavos   int64     `gorm:"default:0;not null" json:"valorJaReservadoCentavos"`
	PrazoDesejado              string    `gorm:"size:7" json:"prazoDesejado"` // YYYY-MM
	Prioridade                 string    `gorm:"size:20;not null" json:"prioridade"` // Alta | Media | Baixa
	CreatedAt                  time.Time `json:"createdAt"`
	UpdatedAt                  time.Time `json:"updatedAt"`
}

// Task representa uma tarefa simples na lista de afazeres.
type Task struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Titulo    string    `gorm:"size:255;not null" json:"titulo"`
	Concluida bool      `gorm:"default:false" json:"concluida"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
