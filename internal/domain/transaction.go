package domain

import (
	"context"
	"time"
)

type Transaction struct {
	ID            string     `json:"id"`
	UserID        string     `json:"user_id"`
	WalletID      string     `json:"wallet_id"`
	Amount        float64    `json:"amount"`
	Category      string     `json:"category"`
	Description   string     `json:"description"`
	Type          string     `json:"type"`
	Source        string     `json:"source"`
	Status        string     `json:"status"`
	CreatedAt     time.Time  `json:"created_at"`
	ClearedAt     *time.Time `json:"cleared_at,omitempty"`
	BankReference *string    `json:"bank_reference,omitempty"`
}

type TransactionSummary struct {
	TotalIncome  float64 `json:"total_income"`
	TotalExpense float64 `json:"total_expense"`
	NetBalance   float64 `json:"net_balance"`
}

type TransactionStatistics struct {
	TotalRevenue                float64   `json:"total_revenue"`
	RevenueChange               float64   `json:"revenue_change"`
	RevenuePercentageChange     float64   `json:"revenue_percentage_change"`
	TotalExpenditure            float64   `json:"total_expenditure"`
	ExpenditureChange           float64   `json:"expenditure_change"`
	ExpenditurePercentageChange float64   `json:"expenditure_percentage_change"`
	WeeklyExpenses              []float64 `json:"weekly_expenses"`
	WeeklyRevenue               []float64 `json:"weekly_revenue"`
}


type TransactionRepository interface {
	Save(ctx context.Context, tx *Transaction) error
	FindByID(ctx context.Context, userID string, id string) (*Transaction, error)
	FindAll(ctx context.Context, userID string, limit, offset int) ([]*Transaction, error)
	Update(ctx context.Context, tx *Transaction) error
	Delete(ctx context.Context, userID string, id string) error
	GetSummary(ctx context.Context, userID string, month string) (*TransactionSummary, error)
	FindByDateRange(ctx context.Context, userID string, start, end time.Time) ([]*Transaction, error)
	FindByBankReference(ctx context.Context, userID string, bankRef string) (*Transaction, error)
	FindPendingByWallet(ctx context.Context, userID string, walletID string) ([]*Transaction, error)
}
