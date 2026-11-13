package handlers

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"hi-finance/internal/models"
	accService "hi-finance/internal/services/accounting"
)

// TransactionHandler gerencia lançamentos contábeis de partidas dobradas e rateios.
type TransactionHandler struct {
	db *gorm.DB
}

// NewTransactionHandler cria uma nova instância do handler de transações.
func NewTransactionHandler(db *gorm.DB) *TransactionHandler {
	return &TransactionHandler{db: db}
}

// BatchCreateTransactions efetiva as partidas dobradas e o rateio em transação atômica ACID.
func (h *TransactionHandler) BatchCreateTransactions(c *fiber.Ctx) error {
	var req accService.BatchTransactionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Payload inválido: " + err.Error()})
	}

	if req.Descricao == "" {
		req.Descricao = "Compra com Talão Digital"
	}
	if req.DataTransacao == "" {
		req.DataTransacao = time.Now().Format("2006-01-02")
	}
	if req.MesReferencia == "" {
		req.MesReferencia = req.DataTransacao[:7]
	}
	if req.TotalInstallments < 1 {
		req.TotalInstallments = 1
	}
	if req.TotalInstallments > 12 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "O parcelamento máximo permitido é 12x"})
	}

	calc, err := accService.ValidateAndCalculate(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	// Execução atômica no banco SQLite
	txErr := h.db.Transaction(func(tx *gorm.DB) error {
		installmentGroupID := ""
		if req.TotalInstallments > 1 {
			installmentGroupID = uuid.New().String()
		}

		baseTime, parseErr := time.Parse("2006-01-02", req.DataTransacao)
		if parseErr != nil {
			baseTime = time.Now()
		}

		contaOrigem := accService.ObterContaOrigem(tx, req.OrigemTipo, req.CarteiraNome)
		contaDespesa := accService.ObterContaDespesa(tx)

		for i := 1; i <= req.TotalInstallments; i++ {
			dataParcela := baseTime.AddDate(0, i-1, 0)
			mesParcela := dataParcela.Format("2006-01")
			dataVenc := dataParcela.Format("2006-01-02")

			valorParcelaTotal := calc.ValorTotalGeral / int64(req.TotalInstallments)
			valorParcelaUsuario := calc.TotalUsuarioCentavos / int64(req.TotalInstallments)

			if i == req.TotalInstallments {
				valorParcelaTotal = calc.ValorTotalGeral - (valorParcelaTotal * int64(req.TotalInstallments-1))
				valorParcelaUsuario = calc.TotalUsuarioCentavos - (valorParcelaUsuario * int64(req.TotalInstallments-1))
			}

			descParcela := req.Descricao
			if req.TotalInstallments > 1 {
				descParcela = fmt.Sprintf("%s (%d/%d)", req.Descricao, i, req.TotalInstallments)
			}

			// 1. Cabeçalho da Transação
			accTx := models.AccountingTransaction{
				Descricao:          descParcela,
				DataTransacao:      dataVenc,
				MesReferencia:      mesParcela,
				ReceiptURL:         req.ReceiptURL,
				InstallmentGroupID: installmentGroupID,
				CurrentInstallment: i,
				TotalInstallments:  req.TotalInstallments,
				ValorTotalCentavos: valorParcelaTotal,
				OrigemCarteira:     req.CarteiraNome,
				CreditCardID:       req.CreditCardID,
			}
			if err := tx.Create(&accTx).Error; err != nil {
				return err
			}

			// 2. Pernas Contábeis (Partidas Dobradas)
			// Crédito: Origem do valor total
			if err := tx.Create(&models.AccountingEntry{
				TransactionID: accTx.ID,
				AccountID:     contaOrigem.ID,
				Tipo:          models.EntryTypeCredit,
				ValorCentavos: valorParcelaTotal,
				Historico:     "Liquidação de talão/fatura: " + descParcela,
			}).Error; err != nil {
				return err
			}

			// Débito: Quota-parte do usuário
			if valorParcelaUsuario > 0 {
				if err := tx.Create(&models.AccountingEntry{
					TransactionID: accTx.ID,
					AccountID:     contaDespesa.ID,
					Tipo:          models.EntryTypeDebit,
					ValorCentavos: valorParcelaUsuario,
					Historico:     "Cota-parte titular: " + descParcela,
				}).Error; err != nil {
					return err
				}
			}

			// Débitos: Contas a Receber dos amigos
			for amigo, valorAmigoTotal := range calc.RateioPorAmigo {
				valorAmigoParcela := valorAmigoTotal / int64(req.TotalInstallments)
				if i == req.TotalInstallments {
					valorAmigoParcela = valorAmigoTotal - (valorAmigoParcela * int64(req.TotalInstallments-1))
				}
				if valorAmigoParcela <= 0 {
					continue
				}

				contaAmigo := accService.ObterOuCriarContaAmigo(tx, amigo)
				if err := tx.Create(&models.AccountingEntry{
					TransactionID: accTx.ID,
					AccountID:     contaAmigo.ID,
					Tipo:          models.EntryTypeDebit,
					ValorCentavos: valorAmigoParcela,
					Historico:     fmt.Sprintf("Rateio com %s (%d/%d)", amigo, i, req.TotalInstallments),
					PessoaNome:    amigo,
				}).Error; err != nil {
					return err
				}

				tx.Model(&contaAmigo).Update("saldo_centavos", gorm.Expr("saldo_centavos + ?", valorAmigoParcela))
			}

			// 3. Integração com Despesa Financeira
			metodoCarteira := req.CarteiraNome
			if metodoCarteira == "" {
				metodoCarteira = "Livre"
			}
			categoria := "Gastos Avulsos / Compras"
			if len(req.Itens) > 0 && req.Itens[0].Categoria != "" {
				categoria = req.Itens[0].Categoria
			}
			if err := tx.Create(&models.Expense{
				Descricao:             descParcela,
				Categoria:             categoria,
				Quantidade:            1,
				ValorUnitarioCentavos: valorParcelaUsuario,
				ValorTotalCentavos:    valorParcelaUsuario,
				MetodoCarteira:        metodoCarteira,
				DataVencimento:        dataVenc,
				MesReferencia:         mesParcela,
				Quitada:               req.OrigemTipo == "CARTEIRA",
				ReceiptURL:            req.ReceiptURL,
				InstallmentGroupID:    installmentGroupID,
				CurrentInstallment:    i,
				TotalInstallments:     req.TotalInstallments,
				TransactionID:         &accTx.ID,
			}).Error; err != nil {
				return err
			}
		}

		if req.JobID != "" {
			tx.Model(&models.ReceiptJob{}).Where("id = ?", req.JobID).Update("status", models.ReceiptJobStatusApplied)
		}

		return nil
	})

	if txErr != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Falha atômica ao gravar transação contábil: " + txErr.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":               "ok",
		"message":              "Transações e rateios efetivados com sucesso em partidas dobradas.",
		"valorTotalCentavos":   calc.ValorTotalGeral,
		"totalUsuarioCentavos": calc.TotalUsuarioCentavos,
		"rateioAmigos":         calc.RateioPorAmigo,
	})
}
