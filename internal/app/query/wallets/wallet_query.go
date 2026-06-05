package wallets

import (
	"context"
	"mono-backend/internal/domain"
)

type WalletQueryUseCase struct {
	walletRepo domain.WalletRepository
}

func NewWalletQueryUseCase(walletRepo domain.WalletRepository) *WalletQueryUseCase {
	return &WalletQueryUseCase{walletRepo: walletRepo}
}

func (uc *WalletQueryUseCase) GetList(ctx context.Context, userID string) ([]*domain.Wallet, error) {
	return uc.walletRepo.FindAll(ctx, userID)
}

func (uc *WalletQueryUseCase) GetByID(ctx context.Context, userID string, id string) (*domain.Wallet, error) {
	return uc.walletRepo.FindByID(ctx, userID, id)
}
