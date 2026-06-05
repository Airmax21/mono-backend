package budgets

import (
	"context"
	"mono-backend/internal/domain"
)

type BudgetQueryUseCase struct {
	budgetRepo domain.BudgetRepository
}

func NewBudgetQueryUseCase(budgetRepo domain.BudgetRepository) *BudgetQueryUseCase {
	return &BudgetQueryUseCase{budgetRepo: budgetRepo}
}

func (uc *BudgetQueryUseCase) GetList(ctx context.Context, userID string) ([]*domain.Budget, error) {
	return uc.budgetRepo.FindAll(ctx, userID)
}

func (uc *BudgetQueryUseCase) GetByID(ctx context.Context, userID string, id string) (*domain.Budget, error) {
	return uc.budgetRepo.FindByID(ctx, userID, id)
}
