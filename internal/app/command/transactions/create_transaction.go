package transactions

import (
	"context"
	"errors"
	"mono-backend/internal/domain"
	"time"

	"github.com/google/uuid"
)

type CreateTransactionDTO struct {
	WalletID    string  `json:"wallet_id" binding:"required"`
	Amount      float64 `json:"amount" binding:"required,gt=0"`
	Category    string  `json:"category" binding:"required"`
	Description string  `json:"description" binding:"required"`
	Type        string  `json:"type" binding:"required,oneof=INCOME EXPENSE"`
}

type CreateTransactionUseCase struct {
	txRepo     domain.TransactionRepository
	walletRepo domain.WalletRepository
}

func NewCreateTransactionUseCase(txRepo domain.TransactionRepository, walletRepo domain.WalletRepository) *CreateTransactionUseCase {
	return &CreateTransactionUseCase{txRepo: txRepo, walletRepo: walletRepo}
}

func (uc *CreateTransactionUseCase) Execute(ctx context.Context, userID string, dto CreateTransactionDTO) (*domain.Transaction, error) {
	if dto.Amount <= 0 {
		return nil, errors.New("amount must be greater than 0")
	}

	wallet, err := uc.walletRepo.FindByID(ctx, userID, dto.WalletID)
	if err != nil {
		return nil, errors.New("wallet not found")
	}

	if dto.Type == "INCOME" {
		wallet.Balance += dto.Amount
	} else {
		wallet.Balance -= dto.Amount
	}

	if err := uc.walletRepo.Update(ctx, wallet); err != nil {
		return nil, err
	}

	tx := &domain.Transaction{
		ID:          uuid.New().String(),
		UserID:      userID,
		WalletID:    dto.WalletID,
		Amount:      dto.Amount,
		Category:    dto.Category,
		Description: dto.Description,
		Type:        dto.Type,
		Source:      "MANUAL",
		Status:      "PENDING",
		CreatedAt:   time.Now(),
	}

	if err := uc.txRepo.Save(ctx, tx); err != nil {
		return nil, err
	}

	return tx, nil
}
