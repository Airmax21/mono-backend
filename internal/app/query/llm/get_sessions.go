package llm

import (
	"context"
	"mono-backend/internal/domain"
)

type GetChatSessionsUseCase struct {
	chatRepo domain.ChatRepository
}

func NewGetChatSessionsUseCase(chatRepo domain.ChatRepository) *GetChatSessionsUseCase {
	return &GetChatSessionsUseCase{chatRepo: chatRepo}
}

func (uc *GetChatSessionsUseCase) Execute(ctx context.Context, userID string) ([]*domain.ChatSession, error) {
	return uc.chatRepo.FindSessionsByUserID(ctx, userID)
}
