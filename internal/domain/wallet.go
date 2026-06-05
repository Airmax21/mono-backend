package domain

import (
	"context"
	"time"
)

type Wallet struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	Balance   float64   `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type WalletRepository interface {
	Save(ctx context.Context, wallet *Wallet) error
	FindByID(ctx context.Context, userID string, id string) (*Wallet, error)
	FindAll(ctx context.Context, userID string) ([]*Wallet, error)
	Update(ctx context.Context, wallet *Wallet) error
	Delete(ctx context.Context, userID string, id string) error
}
