package repository

import (
	"context"
	"mono-backend/internal/domain"
	"mono-backend/internal/infrastructure/repository/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GormWalletRepository struct {
	db *gorm.DB
}

func NewGormWalletRepository(db *gorm.DB) domain.WalletRepository {
	return &GormWalletRepository{db: db}
}

func (r *GormWalletRepository) Save(ctx context.Context, w *domain.Wallet) error {
	walletUUID, err := uuid.Parse(w.ID)
	if err != nil {
		return err
	}
	userUUID, err := uuid.Parse(w.UserID)
	if err != nil {
		return err
	}

	dbModel := model.WalletModel{
		ID:        walletUUID,
		UserID:    userUUID,
		Name:      w.Name,
		Balance:   w.Balance,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
	}

	return r.db.WithContext(ctx).Create(&dbModel).Error
}

func (r *GormWalletRepository) FindByID(ctx context.Context, userID string, id string) (*domain.Wallet, error) {
	var dbModel model.WalletModel
	if err := r.db.WithContext(ctx).First(&dbModel, "id = ? AND user_id = ?", id, userID).Error; err != nil {
		return nil, err
	}

	return &domain.Wallet{
		ID:        dbModel.ID.String(),
		UserID:    dbModel.UserID.String(),
		Name:      dbModel.Name,
		Balance:   dbModel.Balance,
		CreatedAt: dbModel.CreatedAt,
		UpdatedAt: dbModel.UpdatedAt,
	}, nil
}

func (r *GormWalletRepository) FindAll(ctx context.Context, userID string) ([]*domain.Wallet, error) {
	var models []model.WalletModel
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("name asc").Find(&models).Error
	if err != nil {
		return nil, err
	}

	var result []*domain.Wallet
	for _, m := range models {
		result = append(result, &domain.Wallet{
			ID:        m.ID.String(),
			UserID:    m.UserID.String(),
			Name:      m.Name,
			Balance:   m.Balance,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		})
	}

	return result, nil
}

func (r *GormWalletRepository) Update(ctx context.Context, w *domain.Wallet) error {
	return r.db.WithContext(ctx).Model(&model.WalletModel{}).
		Where("id = ? AND user_id = ?", w.ID, w.UserID).
		Updates(map[string]interface{}{
			"name":    w.Name,
			"balance": w.Balance,
		}).Error
}

func (r *GormWalletRepository) Delete(ctx context.Context, userID string, id string) error {
	return r.db.WithContext(ctx).Delete(&model.WalletModel{}, "id = ? AND user_id = ?", id, userID).Error
}
