package transactions

import (
	"context"
	"errors"
	"mono-backend/internal/domain"
	"strings"
	"testing"
	"time"
)

// MockTransactionRepository implements domain.TransactionRepository
type MockTransactionRepository struct {
	savedTxs      []*domain.Transaction
	updatedTxs    []*domain.Transaction
	existingTxs   map[string]*domain.Transaction // Key: BankReference
	pendingTxs    []*domain.Transaction
	saveErr       error
	updateErr     error
	findPendingErr error
}

func (m *MockTransactionRepository) Save(ctx context.Context, tx *domain.Transaction) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.savedTxs = append(m.savedTxs, tx)
	return nil
}

func (m *MockTransactionRepository) FindByID(ctx context.Context, userID string, id string) (*domain.Transaction, error) {
	return nil, nil
}

func (m *MockTransactionRepository) FindAll(ctx context.Context, userID string, limit, offset int) ([]*domain.Transaction, error) {
	return nil, nil
}

func (m *MockTransactionRepository) Update(ctx context.Context, tx *domain.Transaction) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	m.updatedTxs = append(m.updatedTxs, tx)
	return nil
}

func (m *MockTransactionRepository) Delete(ctx context.Context, userID string, id string) error {
	return nil
}

func (m *MockTransactionRepository) GetSummary(ctx context.Context, userID string, month string) (*domain.TransactionSummary, error) {
	return nil, nil
}

func (m *MockTransactionRepository) FindByDateRange(ctx context.Context, userID string, start, end time.Time) ([]*domain.Transaction, error) {
	return nil, nil
}

func (m *MockTransactionRepository) FindByBankReference(ctx context.Context, userID string, bankRef string) (*domain.Transaction, error) {
	if tx, exists := m.existingTxs[bankRef]; exists {
		return tx, nil
	}
	return nil, errors.New("not found")
}

func (m *MockTransactionRepository) FindPendingByWallet(ctx context.Context, userID string, walletID string) ([]*domain.Transaction, error) {
	if m.findPendingErr != nil {
		return nil, m.findPendingErr
	}
	return m.pendingTxs, nil
}

// MockWalletRepository implements domain.WalletRepository
type MockWalletRepository struct {
	wallets   map[string]*domain.Wallet
	updateErr error
}

func (m *MockWalletRepository) Save(ctx context.Context, wallet *domain.Wallet) error {
	return nil
}

func (m *MockWalletRepository) FindByID(ctx context.Context, userID string, id string) (*domain.Wallet, error) {
	if w, exists := m.wallets[id]; exists {
		return w, nil
	}
	return nil, errors.New("wallet not found")
}

func (m *MockWalletRepository) FindAll(ctx context.Context, userID string) ([]*domain.Wallet, error) {
	return nil, nil
}

func (m *MockWalletRepository) Update(ctx context.Context, wallet *domain.Wallet) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	m.wallets[wallet.ID] = wallet
	return nil
}

func (m *MockWalletRepository) Delete(ctx context.Context, userID string, id string) error {
	return nil
}

func TestUploadEStatementUseCase_Execute(t *testing.T) {
	t.Run("success parsing separate debit credit and reconciling", func(t *testing.T) {
		walletID := "wallet-123"
		userID := "user-456"

		wallet := &domain.Wallet{
			ID:      walletID,
			UserID:  userID,
			Balance: 100000,
		}

		// A manual transaction that matches the first row in e-statement:
		// e-statement: amount=50000, type=EXPENSE, date=05/06/2026
		pendingTx := &domain.Transaction{
			ID:        "pending-tx-1",
			UserID:    userID,
			WalletID:  walletID,
			Amount:    50000,
			Type:      "EXPENSE",
			Source:    "MANUAL",
			Status:    "PENDING",
			CreatedAt: time.Date(2026, 6, 5, 12, 0, 0, 0, time.UTC),
		}

		txRepo := &MockTransactionRepository{
			pendingTxs: []*domain.Transaction{pendingTx},
			existingTxs: map[string]*domain.Transaction{
				// MDR-1780704000-Transfer-25000.00 is an existing one that we should skip
				"MDR-1780704000-Transfer-25000.00": {
					ID:            "existing-1",
					BankReference: ptr("MDR-1780704000-Transfer-25000.00"),
				},
			},
		}

		walletRepo := &MockWalletRepository{
			wallets: map[string]*domain.Wallet{
				walletID: wallet,
			},
		}

		// CSV Content:
		// Row 1: matches pendingTx -> Reconciled
		// Row 2: matches existing reference -> Skipped
		// Row 3: no matches -> Created (and wallet balance updated)
		csvContent := `Tanggal,Keterangan,Debet,Kredit
05/06/2026,Belanja Bulanan,50000,0
06/06/2026,Transfer Out,25000,0
07/06/2026,Gaji Bulanan,0,150000
`

		uc := NewUploadEStatementUseCase(txRepo, walletRepo)
		resp, err := uc.Execute(context.Background(), userID, walletID, strings.NewReader(csvContent))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if resp.TotalProcessed != 3 {
			t.Errorf("expected 3 processed, got %d", resp.TotalProcessed)
		}
		if resp.Reconciled != 1 {
			t.Errorf("expected 1 reconciled, got %d", resp.Reconciled)
		}
		if resp.Skipped != 1 {
			t.Errorf("expected 1 skipped, got %d", resp.Skipped)
		}
		if resp.Created != 1 {
			t.Errorf("expected 1 created, got %d", resp.Created)
		}

		// Check Reconciled status change
		if pendingTx.Status != "RECONCILED" {
			t.Errorf("expected matched transaction to be RECONCILED, got %s", pendingTx.Status)
		}
		if pendingTx.Source != "ESTATEMENT" {
			t.Errorf("expected matched transaction source to be ESTATEMENT, got %s", pendingTx.Source)
		}
		if pendingTx.BankReference == nil || *pendingTx.BankReference == "" {
			t.Errorf("expected matched transaction bank reference to be set")
		}

		// Check Created details: Gaji Bulanan should be created and wallet balance updated.
		// Wallet start: 100000
		// Created tx (Gaji Bulanan): INCOME 150000 -> wallet balance: 100000 + 150000 = 250000
		// Reconciled tx: was already manual, balance was already adjusted before.
		// Skipped tx: skipped entirely, no wallet update.
		if wallet.Balance != 250000 {
			t.Errorf("expected wallet balance to be 250000, got %.2f", wallet.Balance)
		}

		if len(txRepo.savedTxs) != 1 {
			t.Fatalf("expected 1 saved transaction, got %d", len(txRepo.savedTxs))
		}
		savedTx := txRepo.savedTxs[0]
		if savedTx.Amount != 150000 || savedTx.Type != "INCOME" || savedTx.Description != "Gaji Bulanan" {
			t.Errorf("saved transaction does not match expected values: %+v", savedTx)
		}
	})

	t.Run("success parsing amount and type", func(t *testing.T) {
		walletID := "wallet-123"
		userID := "user-456"

		wallet := &domain.Wallet{
			ID:      walletID,
			UserID:  userID,
			Balance: 100000,
		}

		txRepo := &MockTransactionRepository{}
		walletRepo := &MockWalletRepository{
			wallets: map[string]*domain.Wallet{
				walletID: wallet,
			},
		}

		// CSV with Amount and Type (db/cr) format:
		// Row 1: EXPENSE (D/db)
		// Row 2: INCOME (K/cr)
		csvContent := `Date,Description,Amount,D/K
05/06/2026,Coffee,35000,D
06/06/2026,Refund,15000,K
`

		uc := NewUploadEStatementUseCase(txRepo, walletRepo)
		resp, err := uc.Execute(context.Background(), userID, walletID, strings.NewReader(csvContent))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if resp.TotalProcessed != 2 {
			t.Errorf("expected 2 processed, got %d", resp.TotalProcessed)
		}
		if resp.Created != 2 {
			t.Errorf("expected 2 created, got %d", resp.Created)
		}

		// Wallet balance: 100000 - 35000 + 15000 = 80000
		if wallet.Balance != 80000 {
			t.Errorf("expected wallet balance to be 80000, got %.2f", wallet.Balance)
		}

		if len(txRepo.savedTxs) != 2 {
			t.Fatalf("expected 2 saved transactions, got %d", len(txRepo.savedTxs))
		}

		t1 := txRepo.savedTxs[0]
		t2 := txRepo.savedTxs[1]

		if t1.Amount != 35000 || t1.Type != "EXPENSE" {
			t.Errorf("expected first tx to be EXPENSE 35000, got %s %.2f", t1.Type, t1.Amount)
		}
		if t2.Amount != 15000 || t2.Type != "INCOME" {
			t.Errorf("expected second tx to be INCOME 15000, got %s %.2f", t2.Type, t2.Amount)
		}
	})

	t.Run("error invalid csv format", func(t *testing.T) {
		walletID := "wallet-123"
		userID := "user-456"
		walletRepo := &MockWalletRepository{
			wallets: map[string]*domain.Wallet{
				walletID: {ID: walletID},
			},
		}

		csvContent := `InvalidHeader,OtherInvalidHeader
value1,value2
`

		uc := NewUploadEStatementUseCase(&MockTransactionRepository{}, walletRepo)
		_, err := uc.Execute(context.Background(), userID, walletID, strings.NewReader(csvContent))
		if err == nil {
			t.Fatalf("expected error due to invalid headers, got nil")
		}
		if !strings.Contains(err.Error(), "unable to identify Date or Description") {
			t.Errorf("expected specific error message, got: %v", err)
		}
	})
}

func ptr(s string) *string {
	return &s
}
