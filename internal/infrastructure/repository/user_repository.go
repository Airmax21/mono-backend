package repository

import (
	"context"
	"mono-backend/internal/domain"
	"mono-backend/internal/infrastructure/repository/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GormUserRepository struct {
	db *gorm.DB
}

func NewGormUserRepository(db *gorm.DB) domain.UserRepository {
	return &GormUserRepository{db: db}
}

func (r *GormUserRepository) Save(ctx context.Context, u *domain.User) error {
	userUUID, err := uuid.Parse(u.ID)
	if err != nil {
		return err
	}

	dbModel := model.UserModel{
		ID:           userUUID,
		Name:         u.Name,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		ProfilePhoto: u.ProfilePhoto,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}

	return r.db.WithContext(ctx).Save(&dbModel).Error
}

func (r *GormUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var dbModel model.UserModel
	if err := r.db.WithContext(ctx).First(&dbModel, "email = ?", email).Error; err != nil {
		return nil, err
	}

	return &domain.User{
		ID:           dbModel.ID.String(),
		Name:         dbModel.Name,
		Email:        dbModel.Email,
		PasswordHash: dbModel.PasswordHash,
		ProfilePhoto: dbModel.ProfilePhoto,
		CreatedAt:    dbModel.CreatedAt,
		UpdatedAt:    dbModel.UpdatedAt,
	}, nil
}

func (r *GormUserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	var dbModel model.UserModel
	if err := r.db.WithContext(ctx).First(&dbModel, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &domain.User{
		ID:           dbModel.ID.String(),
		Name:         dbModel.Name,
		Email:        dbModel.Email,
		PasswordHash: dbModel.PasswordHash,
		ProfilePhoto: dbModel.ProfilePhoto,
		CreatedAt:    dbModel.CreatedAt,
		UpdatedAt:    dbModel.UpdatedAt,
	}, nil
}

type GormUserSessionRepository struct {
	db *gorm.DB
}

func NewGormUserSessionRepository(db *gorm.DB) domain.UserSessionRepository {
	return &GormUserSessionRepository{db: db}
}

func (r *GormUserSessionRepository) Save(ctx context.Context, s *domain.UserSession) error {
	sessionUUID, err := uuid.Parse(s.ID)
	if err != nil {
		return err
	}
	userUUID, err := uuid.Parse(s.UserID)
	if err != nil {
		return err
	}

	dbModel := model.UserSessionModel{
		ID:           sessionUUID,
		UserID:       userUUID,
		RefreshToken: s.RefreshToken,
		ExpiresAt:    s.ExpiresAt,
		CreatedAt:    s.CreatedAt,
	}

	return r.db.WithContext(ctx).Save(&dbModel).Error
}

func (r *GormUserSessionRepository) FindByToken(ctx context.Context, token string) (*domain.UserSession, error) {
	var dbModel model.UserSessionModel
	if err := r.db.WithContext(ctx).First(&dbModel, "refresh_token = ?", token).Error; err != nil {
		return nil, err
	}

	return &domain.UserSession{
		ID:           dbModel.ID.String(),
		UserID:       dbModel.UserID.String(),
		RefreshToken: dbModel.RefreshToken,
		ExpiresAt:    dbModel.ExpiresAt,
		CreatedAt:    dbModel.CreatedAt,
	}, nil
}

func (r *GormUserSessionRepository) DeleteByToken(ctx context.Context, token string) error {
	return r.db.WithContext(ctx).Delete(&model.UserSessionModel{}, "refresh_token = ?", token).Error
}

func (r *GormUserSessionRepository) DeleteByUserID(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Delete(&model.UserSessionModel{}, "user_id = ?", userID).Error
}
