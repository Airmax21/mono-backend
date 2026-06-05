package wallets

import (
	"context"
	"mono-backend/internal/domain"
	"time"

	"github.com/google/uuid"
)

type CreateWalletDTO struct {
	Name string `json:"name" binding:"required"`
}

type CreateWalletUseCase struct {
	walletRepo domain.WalletRepository
}

func NewCreateWalletUseCase(walletRepo domain.WalletRepository) *CreateWalletUseCase {
	return &CreateWalletUseCase{walletRepo: walletRepo}
}

func (uc *CreateWalletUseCase) Execute(ctx context.Context, userID string, dto CreateWalletDTO) (*domain.Wallet, error) {
	wallet := &domain.Wallet{
		ID:        uuid.New().String(),
		UserID:    userID,
		Name:      dto.Name,
		Balance:   0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := uc.walletRepo.Save(ctx, wallet); err != nil {
		return nil, err
	}

	return wallet, nil
}
