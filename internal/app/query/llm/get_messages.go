package llm

import (
	"context"
	"mono-backend/internal/domain"
)

type GetChatMessagesUseCase struct {
	chatRepo domain.ChatRepository
}

func NewGetChatMessagesUseCase(chatRepo domain.ChatRepository) *GetChatMessagesUseCase {
	return &GetChatMessagesUseCase{chatRepo: chatRepo}
}

func (uc *GetChatMessagesUseCase) Execute(ctx context.Context, userID string, sessionID string) ([]*domain.ChatMessage, error) {
	return uc.chatRepo.FindMessagesBySessionID(ctx, userID, sessionID)
}
