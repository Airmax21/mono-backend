package transactions

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"mono-backend/internal/domain"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type UploadEStatementResponse struct {
	TotalProcessed int `json:"total_processed"`
	Reconciled     int `json:"reconciled"`
	Created        int `json:"created"`
	Skipped        int `json:"skipped"`
}

type UploadEStatementUseCase struct {
	txRepo     domain.TransactionRepository
	walletRepo domain.WalletRepository
}

func NewUploadEStatementUseCase(txRepo domain.TransactionRepository, walletRepo domain.WalletRepository) *UploadEStatementUseCase {
	return &UploadEStatementUseCase{txRepo: txRepo, walletRepo: walletRepo}
}

type parsedTransaction struct {
	Date          time.Time
	Description   string
	Amount        float64
	Type          string // INCOME or EXPENSE
	BankReference string
}

func (uc *UploadEStatementUseCase) Execute(ctx context.Context, userID string, walletID string, file io.Reader) (*UploadEStatementResponse, error) {
	// 1. Verify wallet ownership
	wallet, err := uc.walletRepo.FindByID(ctx, userID, walletID)
	if err != nil {
		return nil, errors.New("wallet not found")
	}

	// 2. Parse Mandiri CSV
	parsedTxs, err := uc.parseMandiriCSV(file)
	if err != nil {
		return nil, fmt.Errorf("failed to parse e-statement: %w", err)
	}

	// 3. Fetch all PENDING manual transactions for this wallet
	pendingTxs, err := uc.txRepo.FindPendingByWallet(ctx, userID, walletID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch pending transactions: %w", err)
	}

	resp := &UploadEStatementResponse{}
	resp.TotalProcessed = len(parsedTxs)

	// Keep track of matched manual transactions so we don't double match them
	matchedPendingIDs := make(map[string]bool)

	for _, pTx := range parsedTxs {
		// A. Check if this bank reference has already been imported
		existingTx, err := uc.txRepo.FindByBankReference(ctx, userID, pTx.BankReference)
		if err == nil && existingTx != nil {
			resp.Skipped++
			continue
		}

		// B. Try to reconcile against pending manual transactions
		var matchedTx *domain.Transaction
		for _, pnd := range pendingTxs {
			if matchedPendingIDs[pnd.ID] {
				continue
			}

			// Matching criteria: same amount, same type, date difference within +/- 3 days
			timeDiff := pnd.CreatedAt.Sub(pTx.Date)
			if timeDiff < 0 {
				timeDiff = -timeDiff
			}

			if pnd.Amount == pTx.Amount && pnd.Type == pTx.Type && timeDiff <= 3*24*time.Hour {
				matchedTx = pnd
				break
			}
		}

		if matchedTx != nil {
			// RECONCILE matched manual transaction
			matchedPendingIDs[matchedTx.ID] = true
			matchedTx.Status = "RECONCILED"
			matchedTx.Source = "ESTATEMENT"
			matchedTx.BankReference = &pTx.BankReference
			clearedAt := pTx.Date
			matchedTx.ClearedAt = &clearedAt

			if err := uc.txRepo.Update(ctx, matchedTx); err != nil {
				return nil, err
			}
			resp.Reconciled++
		} else {
			// CREATE new transaction from e-statement
			newTx := &domain.Transaction{
				ID:            uuid.New().String(),
				UserID:        userID,
				WalletID:      walletID,
				Amount:        pTx.Amount,
				Category:      "E-Statement",
				Description:   pTx.Description,
				Type:          pTx.Type,
				Source:        "ESTATEMENT",
				Status:        "RECONCILED",
				CreatedAt:     pTx.Date,
				ClearedAt:     &pTx.Date,
				BankReference: &pTx.BankReference,
			}

			// Adjust wallet balance
			if pTx.Type == "INCOME" {
				wallet.Balance += pTx.Amount
			} else {
				wallet.Balance -= pTx.Amount
			}

			if err := uc.walletRepo.Update(ctx, wallet); err != nil {
				return nil, err
			}

			if err := uc.txRepo.Save(ctx, newTx); err != nil {
				return nil, err
			}
			resp.Created++
		}
	}

	return resp, nil
}

func (uc *UploadEStatementUseCase) parseMandiriCSV(reader io.Reader) ([]parsedTransaction, error) {
	csvReader := csv.NewReader(reader)
	csvReader.LazyQuotes = true
	csvReader.FieldsPerRecord = -1

	rows, err := csvReader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(rows) < 2 {
		return nil, errors.New("empty CSV file or missing headers")
	}

	headers := rows[0]
	dateIdx, descIdx, debitIdx, creditIdx, amountIdx, typeIdx := -1, -1, -1, -1, -1, -1

	for i, h := range headers {
		hClean := strings.ToLower(strings.TrimSpace(h))
		switch {
		case strings.Contains(hClean, "tanggal") || strings.Contains(hClean, "date"):
			dateIdx = i
		case strings.Contains(hClean, "keterangan") || strings.Contains(hClean, "description") || strings.Contains(hClean, "memo"):
			descIdx = i
		case strings.Contains(hClean, "debet") || strings.Contains(hClean, "debit"):
			debitIdx = i
		case strings.Contains(hClean, "kredit") || strings.Contains(hClean, "credit"):
			creditIdx = i
		case strings.Contains(hClean, "jumlah") || strings.Contains(hClean, "amount"):
			amountIdx = i
		case strings.Contains(hClean, "type") || strings.Contains(hClean, "d/k") || strings.Contains(hClean, "db/cr"):
			typeIdx = i
		}
	}

	if dateIdx == -1 || descIdx == -1 {
		return nil, errors.New("unable to identify Date or Description columns in CSV")
	}

	var results []parsedTransaction

	parseDate := func(s string) time.Time {
		s = strings.TrimSpace(s)
		formats := []string{"02/01/06", "02/01/2006", "02-01-2006", "2006-01-02", "02/01/06 15:04"}
		for _, f := range formats {
			if t, err := time.Parse(f, s); err == nil {
				return t
			}
		}
		return time.Now()
	}

	parseAmount := func(s string) float64 {
		s = strings.TrimSpace(s)
		s = strings.ReplaceAll(s, ",", "")
		s = strings.ReplaceAll(s, "\"", "")
		val, _ := strconv.ParseFloat(s, 64)
		return val
	}

	for _, row := range rows[1:] {
		if len(row) <= dateIdx || len(row) <= descIdx {
			continue
		}

		date := parseDate(row[dateIdx])
		desc := strings.TrimSpace(row[descIdx])
		if desc == "" {
			continue
		}

		var amount float64
		var txType string

		if debitIdx != -1 && creditIdx != -1 && len(row) > debitIdx && len(row) > creditIdx {
			debVal := parseAmount(row[debitIdx])
			credVal := parseAmount(row[creditIdx])

			if credVal > 0 {
				amount = credVal
				txType = "INCOME"
			} else if debVal > 0 {
				amount = debVal
				txType = "EXPENSE"
			} else {
				continue
			}
		} else if amountIdx != -1 && len(row) > amountIdx {
			amount = parseAmount(row[amountIdx])
			if amount <= 0 {
				continue
			}

			txType = "EXPENSE"
			if typeIdx != -1 && len(row) > typeIdx {
				tVal := strings.ToUpper(strings.TrimSpace(row[typeIdx]))
				if strings.Contains(tVal, "CR") || strings.Contains(tVal, "K") || strings.Contains(tVal, "IN") {
					txType = "INCOME"
				}
			}
		} else {
			continue
		}

		// Clean up description prefix/suffix length
		cleanDesc := strings.ReplaceAll(desc, " ", "")
		if len(cleanDesc) > 8 {
			cleanDesc = cleanDesc[:8]
		}
		bankRef := fmt.Sprintf("MDR-%d-%s-%.2f", date.Unix(), cleanDesc, amount)

		results = append(results, parsedTransaction{
			Date:          date,
			Description:   desc,
			Amount:        amount,
			Type:          txType,
			BankReference: bankRef,
		})
	}

	return results, nil
}
