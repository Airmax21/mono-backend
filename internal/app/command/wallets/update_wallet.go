package wallets

import (
	"context"
	"errors"
	"mono-backend/internal/domain"
	"time"
)

type UpdateWalletDTO struct {
	ID   string `json:"-"`
	Name string `json:"name" binding:"required"`
}

type UpdateWalletUseCase struct {
	walletRepo domain.WalletRepository
}

func NewUpdateWalletUseCase(walletRepo domain.WalletRepository) *UpdateWalletUseCase {
	return &UpdateWalletUseCase{walletRepo: walletRepo}
}

func (uc *UpdateWalletUseCase) Execute(ctx context.Context, userID string, dto UpdateWalletDTO) (*domain.Wallet, error) {
	wallet, err := uc.walletRepo.FindByID(ctx, userID, dto.ID)
	if err != nil {
		return nil, errors.New("wallet not found")
	}

	wallet.Name = dto.Name
	wallet.UpdatedAt = time.Now()

	if err := uc.walletRepo.Update(ctx, wallet); err != nil {
		return nil, err
	}

	return wallet, nil
}
