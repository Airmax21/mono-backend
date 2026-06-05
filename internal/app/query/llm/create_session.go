package llm

import (
	"context"
	"mono-backend/internal/domain"
	"time"

	"github.com/google/uuid"
)

type CreateChatSessionUseCase struct {
	chatRepo domain.ChatRepository
}

func NewCreateChatSessionUseCase(chatRepo domain.ChatRepository) *CreateChatSessionUseCase {
	return &CreateChatSessionUseCase{chatRepo: chatRepo}
}

func (uc *CreateChatSessionUseCase) Execute(ctx context.Context, userID string, title string) (*domain.ChatSession, error) {
	if title == "" {
		title = "New Chat"
	}
	session := &domain.ChatSession{
		ID:        uuid.New().String(),
		UserID:    userID,
		Title:     title,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := uc.chatRepo.CreateSession(ctx, session)
	if err != nil {
		return nil, err
	}
	return session, nil
}
