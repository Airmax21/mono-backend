package transactions

import (
	"context"
	"mono-backend/internal/domain"
)

type TransactionQueryUseCase struct {
	txRepo domain.TransactionRepository
}

func NewTransactionQueryUseCase(repo domain.TransactionRepository) *TransactionQueryUseCase {
	return &TransactionQueryUseCase{txRepo: repo}
}

func (uc *TransactionQueryUseCase) GetList(ctx context.Context, userID string, page, limit int) ([]*domain.Transaction, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	return uc.txRepo.FindAll(ctx, userID, limit, offset)
}

func (uc *TransactionQueryUseCase) GetMonthlySummary(ctx context.Context, userID string, month string) (*domain.TransactionSummary, error) {
	if month == "" {
		return nil, nil
	}
	return uc.txRepo.GetSummary(ctx, userID, month)
}
