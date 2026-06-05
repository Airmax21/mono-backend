package budgets

import (
	"context"
	"mono-backend/internal/domain"
)

type DeleteBudgetUseCase struct {
	budgetRepo domain.BudgetRepository
}

func NewDeleteBudgetUseCase(budgetRepo domain.BudgetRepository) *DeleteBudgetUseCase {
	return &DeleteBudgetUseCase{budgetRepo: budgetRepo}
}

func (uc *DeleteBudgetUseCase) Execute(ctx context.Context, userID string, id string) error {
	return uc.budgetRepo.Delete(ctx, userID, id)
}
