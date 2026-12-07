package eventbus

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"hi-finance/internal/models"
)

func TestIntegracao_EventBusEReceiptWorker(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "worker.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	if err := db.AutoMigrate(&models.ReceiptJob{}); err != nil {
		t.Fatal(err)
	}

	jobID := fmt.Sprintf("job-int-%d", time.Now().UnixNano())
	job := models.ReceiptJob{
		ID:       jobID,
		FileName: "inexistente.png",
		FilePath: filepath.Join(t.TempDir(), "nao-existe.png"),
		Status:   models.ReceiptJobStatusPending,
	}
	if err := db.Create(&job).Error; err != nil {
		t.Fatalf("erro ao persistir ReceiptJob: %v", err)
	}

	bus := GetBus()
	falhas := bus.Subscribe("receipt:failed")
	worker := NewReceiptWorker(db, bus)
	worker.Start()

	bus.Publish("receipt:uploaded", jobID)

	deadline := time.After(2 * time.Second)
	for {
		select {
		case raw := <-falhas:
			ev, ok := raw.(map[string]interface{})
			if !ok || ev["job_id"] != jobID {
				continue
			}
			var atualizado models.ReceiptJob
			if err := db.First(&atualizado, "id = ?", jobID).Error; err != nil {
				t.Fatalf("erro ao consultar job atualizado: %v", err)
			}
			if atualizado.Status != models.ReceiptJobStatusFailed {
				t.Fatalf("esperava status=%s no banco, obteve %s", models.ReceiptJobStatusFailed, atualizado.Status)
			}
			return
		case <-deadline:
			t.Fatalf("timeout aguardando evento receipt:failed para job %s", jobID)
		}
	}
}
