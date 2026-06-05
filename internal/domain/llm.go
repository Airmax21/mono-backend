package domain

import (
	"context"
	"time"
)

type LLMMessage struct {
	Role    string `json:"role" binding:"required"`
	Content string `json:"content" binding:"required"`
}

type LLMChatRequest struct {
	Model    string       `json:"model"`
	Messages []LLMMessage `json:"messages" binding:"required,gt=0"`
}

type LLMResponseChunk struct {
	Content   string `json:"content"`
	Done      bool   `json:"done"`
	SessionID string `json:"session_id,omitempty"`
}

type LLMService interface {
	ChatStream(ctx context.Context, req LLMChatRequest, onChunk func(chunk LLMResponseChunk) error) error
	SetDefaultModel(model string)
	GetDefaultModel() string
	SetBaseURL(url string)
	GetBaseURL() string
}

type ChatSession struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ChatMessage struct {
	ID        string    `json:"id"`
	SessionID string    `json:"session_id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type ChatRepository interface {
	CreateSession(ctx context.Context, session *ChatSession) error
	GetSessionByID(ctx context.Context, userID string, sessionID string) (*ChatSession, error)
	FindSessionsByUserID(ctx context.Context, userID string) ([]*ChatSession, error)
	DeleteSession(ctx context.Context, userID string, sessionID string) error

	SaveMessage(ctx context.Context, msg *ChatMessage) error
	FindMessagesBySessionID(ctx context.Context, userID string, sessionID string) ([]*ChatMessage, error)
}
