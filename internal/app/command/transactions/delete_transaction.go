package transactions

import (
	"context"
	"errors"
	"mono-backend/internal/domain"
)

type DeleteTransactionUseCase struct {
	txRepo     domain.TransactionRepository
	walletRepo domain.WalletRepository
}

func NewDeleteTransactionUseCase(txRepo domain.TransactionRepository, walletRepo domain.WalletRepository) *DeleteTransactionUseCase {
	return &DeleteTransactionUseCase{txRepo: txRepo, walletRepo: walletRepo}
}

func (uc *DeleteTransactionUseCase) Execute(ctx context.Context, userID string, id string) error {
	tx, err := uc.txRepo.FindByID(ctx, userID, id)
	if err != nil {
		return errors.New("Transaction not found")
	}

	if tx.Status == "RECONCILED" {
		return errors.New("Secure transactions from e-statements are not allowed to be changed")
	}

	wallet, err := uc.walletRepo.FindByID(ctx, userID, tx.WalletID)
	if err != nil {
		return errors.New("wallet not found")
	}

	// Reverse balance impact on deletion
	if tx.Type == "INCOME" {
		wallet.Balance -= tx.Amount
	} else {
		wallet.Balance += tx.Amount
	}

	if err := uc.walletRepo.Update(ctx, wallet); err != nil {
		return err
	}

	return uc.txRepo.Delete(ctx, userID, id)
}
