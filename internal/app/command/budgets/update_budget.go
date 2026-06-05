package budgets

import (
	"context"
	"errors"
	"mono-backend/internal/domain"
	"time"
)

type UpdateBudgetDTO struct {
	ID        string     `json:"-"`
	WalletID  *string    `json:"wallet_id,omitempty"`
	Amount    float64    `json:"amount" binding:"required,gt=0"`
	Spent     float64    `json:"spent"`
	Period    string     `json:"period" binding:"required"`
	Category  string     `json:"category" binding:"required"`
	StartDate time.Time  `json:"start_date"`
	EndDate   *time.Time `json:"end_date,omitempty"`
}

type UpdateBudgetUseCase struct {
	budgetRepo domain.BudgetRepository
}

func NewUpdateBudgetUseCase(budgetRepo domain.BudgetRepository) *UpdateBudgetUseCase {
	return &UpdateBudgetUseCase{budgetRepo: budgetRepo}
}

func (uc *UpdateBudgetUseCase) Execute(ctx context.Context, userID string, dto UpdateBudgetDTO) (*domain.Budget, error) {
	budget, err := uc.budgetRepo.FindByID(ctx, userID, dto.ID)
	if err != nil {
		return nil, errors.New("budget not found")
	}

	startDate := dto.StartDate
	if startDate.IsZero() {
		startDate = budget.StartDate
	}

	budget.WalletID = dto.WalletID
	budget.Amount = dto.Amount
	budget.Spent = dto.Spent
	budget.Period = dto.Period
	budget.Category = dto.Category
	budget.StartDate = startDate
	budget.EndDate = dto.EndDate
	budget.UpdatedAt = time.Now()

	if err := uc.budgetRepo.Update(ctx, budget); err != nil {
		return nil, err
	}

	return budget, nil
}
