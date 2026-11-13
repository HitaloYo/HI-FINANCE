package models

import (
	"time"
)

// ReceiptJobStatus representa os estados da esteira assíncrona do talão.
type ReceiptJobStatus string

const (
	ReceiptJobStatusPending    ReceiptJobStatus = "pending"
	ReceiptJobStatusProcessing ReceiptJobStatus = "processing"
	ReceiptJobStatusCompleted  ReceiptJobStatus = "completed"
	ReceiptJobStatusFailed     ReceiptJobStatus = "failed"
	ReceiptJobStatusApplied    ReceiptJobStatus = "applied"
)

// ReceiptJob armazena o ciclo de vida da extração de um talão fiscal/comprovante.
type ReceiptJob struct {
	ID            string           `gorm:"primaryKey;size:64" json:"id"` // UUID
	FileName      string           `gorm:"size:255;not null" json:"fileName"`
	FilePath      string           `gorm:"size:255;not null" json:"filePath"`
	FileURL       string           `gorm:"size:255;not null" json:"fileUrl"`
	Status        ReceiptJobStatus `gorm:"size:30;not null;index" json:"status"`
	ErrorMessage  string           `gorm:"type:text" json:"errorMessage,omitempty"`
	TotalCentavos int64            `gorm:"default:0;not null" json:"totalCentavos"`
	ExtractedData string           `gorm:"type:text" json:"extractedData,omitempty"` // JSON string de ReceiptExtractedPayload
	CreatedAt     time.Time        `json:"createdAt"`
	UpdatedAt     time.Time        `json:"updatedAt"`
}

// ExtractedItem representa um item extraído da esteira OCR.
type ExtractedItem struct {
	Descricao          string `json:"desc"`
	Quantidade         int    `json:"qty"`
	ValorUnitCentavos  int64  `json:"unit_price"`
	ValorTotalCentavos int64  `json:"total_price"`
	Categoria          string `json:"categoria,omitempty"`
}

// ReceiptExtractedPayload é o contrato transportado no evento receipt:extracted e WebSocket.
type ReceiptExtractedPayload struct {
	JobID         string          `json:"job_id"`
	TotalCentavos int64           `json:"total"`
	Items         []ExtractedItem `json:"items"`
	DataSugerida  string          `json:"data_sugerida,omitempty"`
	LocalSugerido string          `json:"local_sugerido,omitempty"`
}
