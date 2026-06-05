package repository

import (
	"context"
	"mono-backend/internal/domain"
	"mono-backend/internal/infrastructure/repository/model"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GormTransactionRepository struct {
	db *gorm.DB
}

func NewGormTransactionRepository(db *gorm.DB) domain.TransactionRepository {
	return &GormTransactionRepository{db: db}
}

func (r *GormTransactionRepository) Save(ctx context.Context, tx *domain.Transaction) error {
	txUUID, err := uuid.Parse(tx.ID)
	if err != nil {
		return err
	}
	userUUID, err := uuid.Parse(tx.UserID)
	if err != nil {
		return err
	}
	walletUUID, err := uuid.Parse(tx.WalletID)
	if err != nil {
		return err
	}

	dbModel := model.TransactionModel{
		ID:          txUUID,
		UserID:      userUUID,
		WalletID:    walletUUID,
		Amount:      tx.Amount,
		Category:    tx.Category,
		Description: tx.Description,
		TxType:      model.TxType(tx.Type),
		Source:      model.TxSource(tx.Source),
		Status:      model.TxStatus(tx.Status),
		CreatedAt:   tx.CreatedAt,
	}

	result := r.db.WithContext(ctx).Create(&dbModel)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *GormTransactionRepository) FindByID(ctx context.Context, userID string, id string) (*domain.Transaction, error) {
	var dbModel model.TransactionModel
	if err := r.db.WithContext(ctx).First(&dbModel, "id = ? AND user_id = ?", id, userID).Error; err != nil {
		return nil, err
	}

	return &domain.Transaction{
		ID:          dbModel.ID.String(),
		UserID:      dbModel.UserID.String(),
		WalletID:    dbModel.WalletID.String(),
		Amount:      dbModel.Amount,
		Category:    dbModel.Category,
		Description: dbModel.Description,
		Type:        string(dbModel.TxType),
		Source:      string(dbModel.Source),
		Status:      string(dbModel.Status),
		CreatedAt:   dbModel.CreatedAt,
	}, nil
}

func (r *GormTransactionRepository) FindAll(ctx context.Context, userID string, limit, offset int) ([]*domain.Transaction, error) {
	var models []model.TransactionModel
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at desc").Limit(limit).Offset(offset).Find(&models).Error
	if err != nil {
		return nil, err
	}

	var result []*domain.Transaction
	for _, m := range models {
		result = append(result, &domain.Transaction{
			ID:          m.ID.String(),
			UserID:      m.UserID.String(),
			WalletID:    m.WalletID.String(),
			Amount:      m.Amount,
			Category:    m.Category,
			Description: m.Description,
			Type:        string(m.TxType),
			Source:      string(m.Source),
			Status:      string(m.Status),
			CreatedAt:   m.CreatedAt,
		})
	}

	return result, nil
}

func (r *GormTransactionRepository) Update(ctx context.Context, tx *domain.Transaction) error {
	return r.db.WithContext(ctx).Model(&model.TransactionModel{}).
		Where("id = ? AND user_id = ?", tx.ID, tx.UserID).
		Updates(map[string]interface{}{
			"amount":         tx.Amount,
			"category":       tx.Category,
			"description":    tx.Description,
			"tx_type":        model.TxType(tx.Type),
			"source":         model.TxSource(tx.Source),
			"status":         model.TxStatus(tx.Status),
			"cleared_at":     tx.ClearedAt,
			"bank_reference": tx.BankReference,
		}).Error
}

func (r *GormTransactionRepository) Delete(ctx context.Context, userID string, id string) error {
	return r.db.WithContext(ctx).Delete(&model.TransactionModel{}, "id = ? AND user_id = ?", id, userID).Error
}

func (r *GormTransactionRepository) GetSummary(ctx context.Context, userID string, month string) (*domain.TransactionSummary, error) {
	start, err := time.Parse("2006-01", month)
	if err != nil {
		return nil, err
	}
	end := start.AddDate(0, 1, 0)

	var result struct {
		TotalIncome  float64 `gorm:"column:total_income"`
		TotalExpense float64 `gorm:"column:total_expense"`
	}

	err = r.db.WithContext(ctx).
		Model(&model.TransactionModel{}).
		Select("COALESCE(SUM(CASE WHEN tx_type = 'INCOME' THEN amount ELSE 0 END), 0) as total_income, COALESCE(SUM(CASE WHEN tx_type = 'EXPENSE' THEN amount ELSE 0 END), 0) as total_expense").
		Where("user_id = ? AND created_at >= ? AND created_at < ?", userID, start, end).
		Scan(&result).Error

	if err != nil {
		return nil, err
	}

	return &domain.TransactionSummary{
		TotalIncome:  result.TotalIncome,
		TotalExpense: result.TotalExpense,
		NetBalance:   result.TotalIncome - result.TotalExpense,
	}, nil
}

func (r *GormTransactionRepository) FindByDateRange(ctx context.Context, userID string, start, end time.Time) ([]*domain.Transaction, error) {
	var models []model.TransactionModel
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND created_at >= ? AND created_at < ?", userID, start, end).
		Order("created_at desc").
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	var result []*domain.Transaction
	for _, m := range models {
		result = append(result, &domain.Transaction{
			ID:          m.ID.String(),
			UserID:      m.UserID.String(),
			WalletID:    m.WalletID.String(),
			Amount:      m.Amount,
			Category:    m.Category,
			Description: m.Description,
			Type:        string(m.TxType),
			Source:      string(m.Source),
			Status:      string(m.Status),
			CreatedAt:   m.CreatedAt,
		})
	}

	return result, nil
}

func (r *GormTransactionRepository) FindByBankReference(ctx context.Context, userID string, bankRef string) (*domain.Transaction, error) {
	var dbModel model.TransactionModel
	err := r.db.WithContext(ctx).First(&dbModel, "user_id = ? AND bank_reference = ?", userID, bankRef).Error
	if err != nil {
		return nil, err
	}

	return &domain.Transaction{
		ID:            dbModel.ID.String(),
		UserID:        dbModel.UserID.String(),
		WalletID:      dbModel.WalletID.String(),
		Amount:        dbModel.Amount,
		Category:      dbModel.Category,
		Description:   dbModel.Description,
		Type:          string(dbModel.TxType),
		Source:        string(dbModel.Source),
		Status:        string(dbModel.Status),
		CreatedAt:     dbModel.CreatedAt,
		ClearedAt:     dbModel.ClearedAt,
		BankReference: dbModel.BankReference,
	}, nil
}

func (r *GormTransactionRepository) FindPendingByWallet(ctx context.Context, userID string, walletID string) ([]*domain.Transaction, error) {
	var models []model.TransactionModel
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND wallet_id = ? AND status = 'PENDING'", userID, walletID).
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	var result []*domain.Transaction
	for _, m := range models {
		result = append(result, &domain.Transaction{
			ID:            m.ID.String(),
			UserID:        m.UserID.String(),
			WalletID:      m.WalletID.String(),
			Amount:        m.Amount,
			Category:      m.Category,
			Description:   m.Description,
			Type:          string(m.TxType),
			Source:        string(m.Source),
			Status:        string(m.Status),
			CreatedAt:     m.CreatedAt,
			ClearedAt:     m.ClearedAt,
			BankReference: m.BankReference,
		})
	}
	return result, nil
}
