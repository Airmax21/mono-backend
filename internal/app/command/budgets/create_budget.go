package budgets

import (
	"context"
	"mono-backend/internal/domain"
	"time"

	"github.com/google/uuid"
)

type CreateBudgetDTO struct {
	WalletID  *string    `json:"wallet_id,omitempty"`
	Amount    float64    `json:"amount" binding:"required,gt=0"`
	Period    string     `json:"period" binding:"required"`
	Category  string     `json:"category" binding:"required"`
	StartDate time.Time  `json:"start_date"`
	EndDate   *time.Time `json:"end_date,omitempty"`
}

type CreateBudgetUseCase struct {
	budgetRepo domain.BudgetRepository
}

func NewCreateBudgetUseCase(budgetRepo domain.BudgetRepository) *CreateBudgetUseCase {
	return &CreateBudgetUseCase{budgetRepo: budgetRepo}
}

func (uc *CreateBudgetUseCase) Execute(ctx context.Context, userID string, dto CreateBudgetDTO) (*domain.Budget, error) {
	startDate := dto.StartDate
	if startDate.IsZero() {
		startDate = time.Now()
	}

	budget := &domain.Budget{
		ID:        uuid.New().String(),
		UserID:    userID,
		WalletID:  dto.WalletID,
		Amount:    dto.Amount,
		Spent:     0,
		Period:    dto.Period,
		Category:  dto.Category,
		StartDate: startDate,
		EndDate:   dto.EndDate,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := uc.budgetRepo.Save(ctx, budget); err != nil {
		return nil, err
	}

	return budget, nil
}
