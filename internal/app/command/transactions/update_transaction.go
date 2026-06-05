package transactions

import (
	"context"
	"errors"
	"mono-backend/internal/domain"
)

type UpdateTransactionDTO struct {
	ID          string  `json:"-"`
	Amount      float64 `json:"amount" binding:"required,gt=0"`
	Category    string  `json:"category" binding:"required"`
	Description string  `json:"description" binding:"required"`
	Type        string  `json:"type" binding:"required,oneof=INCOME EXPENSE"`
}

type UpdateTransactionUseCase struct {
	txRepo     domain.TransactionRepository
	walletRepo domain.WalletRepository
}

func NewUpdateTransactionUseCase(txRepo domain.TransactionRepository, walletRepo domain.WalletRepository) *UpdateTransactionUseCase {
	return &UpdateTransactionUseCase{txRepo: txRepo, walletRepo: walletRepo}
}

func (uc *UpdateTransactionUseCase) Execute(ctx context.Context, userID string, dto UpdateTransactionDTO) (*domain.Transaction, error) {
	tx, err := uc.txRepo.FindByID(ctx, userID, dto.ID)
	if err != nil {
		return nil, errors.New("Transaction not found")
	}

	if tx.Status == "RECONCILED" {
		return nil, errors.New("Secure transactions from e-statements are not allowed to be changed")
	}

	wallet, err := uc.walletRepo.FindByID(ctx, userID, tx.WalletID)
	if err != nil {
		return nil, errors.New("wallet not found")
	}

	// Reverse old transaction balance adjustment
	if tx.Type == "INCOME" {
		wallet.Balance -= tx.Amount
	} else {
		wallet.Balance += tx.Amount
	}

	// Apply new transaction balance adjustment
	if dto.Type == "INCOME" {
		wallet.Balance += dto.Amount
	} else {
		wallet.Balance -= dto.Amount
	}

	if err := uc.walletRepo.Update(ctx, wallet); err != nil {
		return nil, err
	}

	tx.Amount = dto.Amount
	tx.Category = dto.Category
	tx.Description = dto.Description
	tx.Type = dto.Type

	if err := uc.txRepo.Update(ctx, tx); err != nil {
		return nil, err
	}

	return tx, nil
}
