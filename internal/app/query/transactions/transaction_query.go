package transactions

import (
	"context"
	"mono-backend/internal/domain"
	"time"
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

func (uc *TransactionQueryUseCase) GetStatistics(ctx context.Context, userID string, monthStr string) (*domain.TransactionStatistics, error) {
	var targetTime time.Time
	var err error
	if monthStr == "" {
		targetTime = time.Now()
	} else {
		targetTime, err = time.Parse("2006-01", monthStr)
		if err != nil {
			return nil, err
		}
	}

	currentMonthStr := targetTime.Format("2006-01")

	// Get current month summary
	currSummary, err := uc.txRepo.GetSummary(ctx, userID, currentMonthStr)
	if err != nil {
		return nil, err
	}

	// Get previous month summary
	prevTime := targetTime.AddDate(0, -1, 0)
	prevMonthStr := prevTime.Format("2006-01")
	prevSummary, err := uc.txRepo.GetSummary(ctx, userID, prevMonthStr)
	if err != nil {
		return nil, err
	}

	// Calculations
	totalRevenue := currSummary.TotalIncome
	totalExpenditure := currSummary.TotalExpense

	revenueChange := totalRevenue - prevSummary.TotalIncome
	var revenuePct float64
	if prevSummary.TotalIncome > 0 {
		revenuePct = (revenueChange / prevSummary.TotalIncome) * 100
	} else if totalRevenue > 0 {
		revenuePct = 100.0
	}

	expenditureChange := totalExpenditure - prevSummary.TotalExpense
	var expenditurePct float64
	if prevSummary.TotalExpense > 0 {
		expenditurePct = (expenditureChange / prevSummary.TotalExpense) * 100
	} else if totalExpenditure > 0 {
		expenditurePct = 100.0
	}

	// Calculate Weekly Expenses for current month
	startOfMonth := time.Date(targetTime.Year(), targetTime.Month(), 1, 0, 0, 0, 0, targetTime.Location())
	endOfMonth := startOfMonth.AddDate(0, 1, 0)

	txs, err := uc.txRepo.FindByDateRange(ctx, userID, startOfMonth, endOfMonth)
	if err != nil {
		return nil, err
	}

	weeklyExpenses := make([]float64, 4)
	weeklyRevenue := make([]float64, 4)
	for _, tx := range txs {
		day := tx.CreatedAt.Day()
		var targetArray []float64
		if tx.Type == "EXPENSE" {
			targetArray = weeklyExpenses
		} else if tx.Type == "INCOME" {
			targetArray = weeklyRevenue
		} else {
			continue
		}

		if day >= 1 && day <= 7 {
			targetArray[0] += tx.Amount
		} else if day >= 8 && day <= 14 {
			targetArray[1] += tx.Amount
		} else if day >= 15 && day <= 21 {
			targetArray[2] += tx.Amount
		} else {
			targetArray[3] += tx.Amount
		}
	}

	return &domain.TransactionStatistics{
		TotalRevenue:                totalRevenue,
		RevenueChange:               revenueChange,
		RevenuePercentageChange:     revenuePct,
		TotalExpenditure:            totalExpenditure,
		ExpenditureChange:           expenditureChange,
		ExpenditurePercentageChange: expenditurePct,
		WeeklyExpenses:              weeklyExpenses,
		WeeklyRevenue:               weeklyRevenue,
	}, nil
}
