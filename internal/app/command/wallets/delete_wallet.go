package wallets

import (
	"context"
	"errors"
	"mono-backend/internal/domain"
)

type DeleteWalletUseCase struct {
	walletRepo domain.WalletRepository
}

func NewDeleteWalletUseCase(walletRepo domain.WalletRepository) *DeleteWalletUseCase {
	return &DeleteWalletUseCase{walletRepo: walletRepo}
}

func (uc *DeleteWalletUseCase) Execute(ctx context.Context, userID string, id string) error {
	_, err := uc.walletRepo.FindByID(ctx, userID, id)
	if err != nil {
		return errors.New("wallet not found")
	}

	return uc.walletRepo.Delete(ctx, userID, id)
}
