package finance

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"rh-digital/internal/models"
)

// SyncMonth sincroniza de forma idempotente as rendas fixas e despesas recorrentes do mês anterior.
func SyncMonth(db *gorm.DB, targetMonth string) (int, error) {
	t, err := time.Parse("2006-01", targetMonth)
	if err != nil {
		return 0, fmt.Errorf("formato de mês inválido: use YYYY-MM")
	}

	prevMonth := t.AddDate(0, -1, 0).Format("2006-01")

	var prevIncomes []models.Income
	db.Where("tipo = ? AND mes_referencia = ?", "Fixa", prevMonth).Find(&prevIncomes)
	if len(prevIncomes) == 0 {
		db.Where("tipo = ? AND mes_referencia < ?", "Fixa", targetMonth).Order("mes_referencia desc").Find(&prevIncomes)
	}

	var prevExpenses []models.Expense
	db.Where("recorrente_mensal = ? AND mes_referencia = ?", true, prevMonth).Find(&prevExpenses)
	if len(prevExpenses) == 0 {
		db.Where("recorrente_mensal = ? AND mes_referencia < ?", true, targetMonth).Order("mes_referencia desc").Find(&prevExpenses)
	}

	criados := 0

	// Sincronizar Incomes
	for _, inc := range prevIncomes {
		origemID := inc.ID
		if inc.OrigemID != nil {
			origemID = *inc.OrigemID
		}

		var count int64
		db.Model(&models.Income{}).Where("origem_id = ? AND mes_referencia = ?", origemID, targetMonth).Count(&count)
		if count == 0 {
			novo := models.Income{
				Descricao:         inc.Descricao,
				ValorCentavos:     inc.ValorCentavos,
				Tipo:              inc.Tipo,
				CategoriaCarteira: inc.CategoriaCarteira,
				DiaRecebimento:    inc.DiaRecebimento,
				MesReferencia:     targetMonth,
				Recebido:          false,
				OrigemID:          &origemID,
			}
			if err := db.Create(&novo).Error; err == nil {
				criados++
			}
		}
	}

	// Sincronizar Expenses
	for _, exp := range prevExpenses {
		origemID := exp.ID
		if exp.OrigemID != nil {
			origemID = *exp.OrigemID
		}

		var count int64
		db.Model(&models.Expense{}).Where("origem_id = ? AND mes_referencia = ?", origemID, targetMonth).Count(&count)
		if count == 0 {
			diaVencimento := "05"
			partes := strings.Split(exp.DataVencimento, "-")
			if len(partes) == 3 {
				diaVencimento = partes[2]
			}
			diaInt, _ := strconv.Atoi(diaVencimento)
			if diaInt > 28 {
				diaInt = 28
			}
			novaDataVenc := fmt.Sprintf("%s-%02d", targetMonth, diaInt)

			novo := models.Expense{
				Descricao:             exp.Descricao,
				Categoria:             exp.Categoria,
				Quantidade:            exp.Quantidade,
				ValorUnitarioCentavos: exp.ValorUnitarioCentavos,
				ValorTotalCentavos:    exp.ValorTotalCentavos,
				MetodoCarteira:        exp.MetodoCarteira,
				DataVencimento:        novaDataVenc,
				MesReferencia:         targetMonth,
				Quitada:               false,
				RecorrenteMensal:      true,
				OrigemID:              &origemID,
			}
			if err := db.Create(&novo).Error; err == nil {
				criados++
			}
		}
	}

	return criados, nil
}
