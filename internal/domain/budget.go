package domain

import (
	"context"
	"time"
)

type Budget struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	WalletID  *string    `json:"wallet_id,omitempty"`
	Amount    float64    `json:"amount"`
	Spent     float64    `json:"spent"`
	Period    string     `json:"period"` // weekly, monthly, yearly
	Category  string     `json:"category"`
	StartDate time.Time  `json:"start_date"`
	EndDate   *time.Time `json:"end_date,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type BudgetRepository interface {
	Save(ctx context.Context, budget *Budget) error
	FindByID(ctx context.Context, userID string, id string) (*Budget, error)
	FindAll(ctx context.Context, userID string) ([]*Budget, error)
	Update(ctx context.Context, budget *Budget) error
	Delete(ctx context.Context, userID string, id string) error
}
