package llm

import (
	"context"
	"mono-backend/internal/domain"
)

type DeleteChatSessionUseCase struct {
	chatRepo domain.ChatRepository
}

func NewDeleteChatSessionUseCase(chatRepo domain.ChatRepository) *DeleteChatSessionUseCase {
	return &DeleteChatSessionUseCase{chatRepo: chatRepo}
}

func (uc *DeleteChatSessionUseCase) Execute(ctx context.Context, userID string, sessionID string) error {
	return uc.chatRepo.DeleteSession(ctx, userID, sessionID)
}
