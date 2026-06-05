package repository

import (
	"context"
	"mono-backend/internal/domain"
	"mono-backend/internal/infrastructure/repository/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GormBudgetRepository struct {
	db *gorm.DB
}

func NewGormBudgetRepository(db *gorm.DB) domain.BudgetRepository {
	return &GormBudgetRepository{db: db}
}

func (r *GormBudgetRepository) Save(ctx context.Context, b *domain.Budget) error {
	budgetUUID, err := uuid.Parse(b.ID)
	if err != nil {
		return err
	}
	userUUID, err := uuid.Parse(b.UserID)
	if err != nil {
		return err
	}

	var walletUUID *uuid.UUID
	if b.WalletID != nil && *b.WalletID != "" {
		parsed, err := uuid.Parse(*b.WalletID)
		if err == nil {
			walletUUID = &parsed
		}
	}

	dbModel := model.BudgetModel{
		ID:        budgetUUID,
		UserID:    userUUID,
		WalletID:  walletUUID,
		Amount:    b.Amount,
		Spent:     b.Spent,
		Period:    b.Period,
		Category:  b.Category,
		StartDate: b.StartDate,
		EndDate:   b.EndDate,
		CreatedAt: b.CreatedAt,
		UpdatedAt: b.UpdatedAt,
	}

	return r.db.WithContext(ctx).Create(&dbModel).Error
}

func (r *GormBudgetRepository) FindByID(ctx context.Context, userID string, id string) (*domain.Budget, error) {
	var dbModel model.BudgetModel
	if err := r.db.WithContext(ctx).First(&dbModel, "id = ? AND user_id = ?", id, userID).Error; err != nil {
		return nil, err
	}

	var walletIDStr *string
	if dbModel.WalletID != nil {
		str := dbModel.WalletID.String()
		walletIDStr = &str
	}

	return &domain.Budget{
		ID:        dbModel.ID.String(),
		UserID:    dbModel.UserID.String(),
		WalletID:  walletIDStr,
		Amount:    dbModel.Amount,
		Spent:     dbModel.Spent,
		Period:    dbModel.Period,
		Category:  dbModel.Category,
		StartDate: dbModel.StartDate,
		EndDate:   dbModel.EndDate,
		CreatedAt: dbModel.CreatedAt,
		UpdatedAt: dbModel.UpdatedAt,
	}, nil
}

func (r *GormBudgetRepository) FindAll(ctx context.Context, userID string) ([]*domain.Budget, error) {
	var models []model.BudgetModel
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at desc").Find(&models).Error
	if err != nil {
		return nil, err
	}

	var result []*domain.Budget
	for _, m := range models {
		var walletIDStr *string
		if m.WalletID != nil {
			str := m.WalletID.String()
			walletIDStr = &str
		}

		result = append(result, &domain.Budget{
			ID:        m.ID.String(),
			UserID:    m.UserID.String(),
			WalletID:  walletIDStr,
			Amount:    m.Amount,
			Spent:     m.Spent,
			Period:    m.Period,
			Category:  m.Category,
			StartDate: m.StartDate,
			EndDate:   m.EndDate,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		})
	}

	return result, nil
}

func (r *GormBudgetRepository) Update(ctx context.Context, b *domain.Budget) error {
	var walletUUID *uuid.UUID
	if b.WalletID != nil && *b.WalletID != "" {
		parsed, err := uuid.Parse(*b.WalletID)
		if err == nil {
			walletUUID = &parsed
		}
	}

	return r.db.WithContext(ctx).Model(&model.BudgetModel{}).
		Where("id = ? AND user_id = ?", b.ID, b.UserID).
		Updates(map[string]interface{}{
			"wallet_id":  walletUUID,
			"amount":     b.Amount,
			"spent":      b.Spent,
			"period":     b.Period,
			"category":   b.Category,
			"start_date": b.StartDate,
			"end_date":   b.EndDate,
			"updated_at": b.UpdatedAt,
		}).Error
}

func (r *GormBudgetRepository) Delete(ctx context.Context, userID string, id string) error {
	return r.db.WithContext(ctx).Delete(&model.BudgetModel{}, "id = ? AND user_id = ?", id, userID).Error
}
