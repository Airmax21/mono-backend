package llm

import (
	"context"
	"fmt"
	"mono-backend/internal/domain"
	"strings"
	"time"

	"github.com/google/uuid"
)

type ChatRequestDTO struct {
	SessionID string `json:"session_id"`
	Message   string `json:"message" binding:"required"`
	Model     string `json:"model"`
}

type ChatStreamUseCase struct {
	llmService domain.LLMService
	chatRepo   domain.ChatRepository
}

func NewChatStreamUseCase(llmService domain.LLMService, chatRepo domain.ChatRepository) *ChatStreamUseCase {
	return &ChatStreamUseCase{llmService: llmService, chatRepo: chatRepo}
}

func (uc *ChatStreamUseCase) Execute(ctx context.Context, userID string, req ChatRequestDTO, onChunk func(domain.LLMResponseChunk) error) error {
	sessionID := req.SessionID
	var session *domain.ChatSession
	var err error

	// 1. Resolve or Create Chat Session
	if sessionID == "" {
		// Auto create session
		title := req.Message
		if len(title) > 40 {
			title = title[:37] + "..."
		}
		session = &domain.ChatSession{
			ID:        uuid.New().String(),
			UserID:    userID,
			Title:     title,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := uc.chatRepo.CreateSession(ctx, session); err != nil {
			return fmt.Errorf("failed to create chat session: %w", err)
		}
		sessionID = session.ID
	} else {
		// Verify session ownership
		session, err = uc.chatRepo.GetSessionByID(ctx, userID, sessionID)
		if err != nil {
			return fmt.Errorf("chat session not found or unauthorized: %w", err)
		}
	}

	// 2. Save User Message
	userMsg := &domain.ChatMessage{
		ID:        uuid.New().String(),
		SessionID: sessionID,
		Role:      "user",
		Content:   req.Message,
		CreatedAt: time.Now(),
	}
	if err := uc.chatRepo.SaveMessage(ctx, userMsg); err != nil {
		return fmt.Errorf("failed to save user message: %w", err)
	}

	// 3. Retrieve chat message history to pass as LLM context
	history, err := uc.chatRepo.FindMessagesBySessionID(ctx, userID, sessionID)
	if err != nil {
		return fmt.Errorf("failed to load message history: %w", err)
	}

	// Build LLM messages payload
	var llmMessages []domain.LLMMessage
	llmMessages = append(llmMessages, domain.LLMMessage{
		Role:    "system",
		Content: "You are Antigravity, a helpful financial planning assistant assistant.",
	})
	for _, h := range history {
		llmMessages = append(llmMessages, domain.LLMMessage{
			Role:    h.Role,
			Content: h.Content,
		})
	}

	llmReq := domain.LLMChatRequest{
		Model:    req.Model,
		Messages: llmMessages,
	}

	// Keep track of total assistant response text
	var fullResponseBuilder strings.Builder

	// Call LLM
	err = uc.llmService.ChatStream(ctx, llmReq, func(chunk domain.LLMResponseChunk) error {
		fullResponseBuilder.WriteString(chunk.Content)

		// Inject sessionID into the chunk so the frontend knows what session this is
		chunk.SessionID = sessionID

		return onChunk(chunk)
	})
	if err != nil {
		return err
	}

	// 4. Save Assistant Message once complete
	assistantMsg := &domain.ChatMessage{
		ID:        uuid.New().String(),
		SessionID: sessionID,
		Role:      "assistant",
		Content:   fullResponseBuilder.String(),
		CreatedAt: time.Now(),
	}
	if err := uc.chatRepo.SaveMessage(ctx, assistantMsg); err != nil {
		return fmt.Errorf("failed to save assistant response: %w", err)
	}

	return nil
}
