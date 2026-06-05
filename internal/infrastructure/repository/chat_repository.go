package repository

import (
	"context"
	"errors"
	"mono-backend/internal/domain"
	"mono-backend/internal/infrastructure/repository/model"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GormChatRepository struct {
	db *gorm.DB
}

func NewGormChatRepository(db *gorm.DB) domain.ChatRepository {
	return &GormChatRepository{db: db}
}

func (r *GormChatRepository) CreateSession(ctx context.Context, session *domain.ChatSession) error {
	sessionUUID, err := uuid.Parse(session.ID)
	if err != nil {
		return err
	}
	userUUID, err := uuid.Parse(session.UserID)
	if err != nil {
		return err
	}

	dbModel := model.ChatSessionModel{
		ID:        sessionUUID,
		UserID:    userUUID,
		Title:     session.Title,
		CreatedAt: session.CreatedAt,
		UpdatedAt: session.UpdatedAt,
	}

	return r.db.WithContext(ctx).Create(&dbModel).Error
}

func (r *GormChatRepository) GetSessionByID(ctx context.Context, userID string, sessionID string) (*domain.ChatSession, error) {
	var dbModel model.ChatSessionModel
	err := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", sessionID, userID).First(&dbModel).Error
	if err != nil {
		return nil, err
	}

	return &domain.ChatSession{
		ID:        dbModel.ID.String(),
		UserID:    dbModel.UserID.String(),
		Title:     dbModel.Title,
		CreatedAt: dbModel.CreatedAt,
		UpdatedAt: dbModel.UpdatedAt,
	}, nil
}

func (r *GormChatRepository) FindSessionsByUserID(ctx context.Context, userID string) ([]*domain.ChatSession, error) {
	var dbModels []model.ChatSessionModel
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("updated_at desc").Find(&dbModels).Error
	if err != nil {
		return nil, err
	}

	var results []*domain.ChatSession
	for _, m := range dbModels {
		results = append(results, &domain.ChatSession{
			ID:        m.ID.String(),
			UserID:    m.UserID.String(),
			Title:     m.Title,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		})
	}
	return results, nil
}

func (r *GormChatRepository) DeleteSession(ctx context.Context, userID string, sessionID string) error {
	return r.db.WithContext(ctx).Where("id = ? AND user_id = ?", sessionID, userID).Delete(&model.ChatSessionModel{}).Error
}

func (r *GormChatRepository) SaveMessage(ctx context.Context, msg *domain.ChatMessage) error {
	msgUUID, err := uuid.Parse(msg.ID)
	if err != nil {
		return err
	}
	sessionUUID, err := uuid.Parse(msg.SessionID)
	if err != nil {
		return err
	}

	dbModel := model.ChatMessageModel{
		ID:        msgUUID,
		SessionID: sessionUUID,
		Role:      msg.Role,
		Content:   msg.Content,
		CreatedAt: msg.CreatedAt,
	}

	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Create(&dbModel).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Update the session's updated_at timestamp
	if err := tx.Model(&model.ChatSessionModel{}).Where("id = ?", sessionUUID).Update("updated_at", time.Now()).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (r *GormChatRepository) FindMessagesBySessionID(ctx context.Context, userID string, sessionID string) ([]*domain.ChatMessage, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.ChatSessionModel{}).Where("id = ? AND user_id = ?", sessionID, userID).Count(&count).Error
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, errors.New("chat session not found or unauthorized")
	}

	var dbModels []model.ChatMessageModel
	err = r.db.WithContext(ctx).Where("session_id = ?", sessionID).Order("created_at asc").Find(&dbModels).Error
	if err != nil {
		return nil, err
	}

	var results []*domain.ChatMessage
	for _, m := range dbModels {
		results = append(results, &domain.ChatMessage{
			ID:        m.ID.String(),
			SessionID: m.SessionID.String(),
			Role:      m.Role,
			Content:   m.Content,
			CreatedAt: m.CreatedAt,
		})
	}
	return results, nil
}
