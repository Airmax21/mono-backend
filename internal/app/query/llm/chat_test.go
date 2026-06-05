package llm

import (
	"context"
	"errors"
	"mono-backend/internal/domain"
	"strings"
	"testing"
	"time"
)

// MockChatRepository implements domain.ChatRepository
type MockChatRepository struct {
	sessions map[string]*domain.ChatSession
	messages map[string][]*domain.ChatMessage
}

func NewMockChatRepository() *MockChatRepository {
	return &MockChatRepository{
		sessions: make(map[string]*domain.ChatSession),
		messages: make(map[string][]*domain.ChatMessage),
	}
}

func (m *MockChatRepository) CreateSession(ctx context.Context, session *domain.ChatSession) error {
	m.sessions[session.ID] = session
	return nil
}

func (m *MockChatRepository) GetSessionByID(ctx context.Context, userID string, sessionID string) (*domain.ChatSession, error) {
	s, exists := m.sessions[sessionID]
	if !exists || s.UserID != userID {
		return nil, errors.New("not found")
	}
	return s, nil
}

func (m *MockChatRepository) FindSessionsByUserID(ctx context.Context, userID string) ([]*domain.ChatSession, error) {
	var list []*domain.ChatSession
	for _, s := range m.sessions {
		if s.UserID == userID {
			list = append(list, s)
		}
	}
	return list, nil
}

func (m *MockChatRepository) DeleteSession(ctx context.Context, userID string, sessionID string) error {
	s, exists := m.sessions[sessionID]
	if !exists || s.UserID != userID {
		return errors.New("not found")
	}
	delete(m.sessions, sessionID)
	delete(m.messages, sessionID)
	return nil
}

func (m *MockChatRepository) SaveMessage(ctx context.Context, msg *domain.ChatMessage) error {
	m.messages[msg.SessionID] = append(m.messages[msg.SessionID], msg)
	return nil
}

func (m *MockChatRepository) FindMessagesBySessionID(ctx context.Context, userID string, sessionID string) ([]*domain.ChatMessage, error) {
	s, exists := m.sessions[sessionID]
	if !exists || s.UserID != userID {
		return nil, errors.New("unauthorized or not found")
	}
	return m.messages[sessionID], nil
}

// MockLLMService implements domain.LLMService
type MockLLMService struct {
	defaultModel string
	baseURL      string
	ResponseText string
}

func (m *MockLLMService) ChatStream(ctx context.Context, req domain.LLMChatRequest, onChunk func(chunk domain.LLMResponseChunk) error) error {
	// Simulate streaming response text
	words := strings.Fields(m.ResponseText)
	for i, w := range words {
		var content string
		if i > 0 {
			content = " " + w
		} else {
			content = w
		}
		err := onChunk(domain.LLMResponseChunk{
			Content: content,
			Done:    false,
		})
		if err != nil {
			return err
		}
	}
	// Final done chunk
	return onChunk(domain.LLMResponseChunk{
		Done: true,
	})
}

func (m *MockLLMService) SetDefaultModel(model string) { m.defaultModel = model }
func (m *MockLLMService) GetDefaultModel() string      { return m.defaultModel }
func (m *MockLLMService) SetBaseURL(url string)        { m.baseURL = url }
func (m *MockLLMService) GetBaseURL() string           { return m.baseURL }

func TestChatStreamUseCase_Execute(t *testing.T) {
	userID := "user-1"
	chatRepo := NewMockChatRepository()
	llmService := &MockLLMService{
		ResponseText: "Here is your simulated advice.",
	}

	uc := NewChatStreamUseCase(llmService, chatRepo)

	t.Run("auto-create session on empty session_id", func(t *testing.T) {
		req := ChatRequestDTO{
			SessionID: "",
			Message:   "How do I save money?",
		}

		var receivedChunks []string
		var lastSessionID string

		err := uc.Execute(context.Background(), userID, req, func(chunk domain.LLMResponseChunk) error {
			if chunk.Content != "" {
				receivedChunks = append(receivedChunks, chunk.Content)
			}
			lastSessionID = chunk.SessionID
			return nil
		})

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if lastSessionID == "" {
			t.Errorf("expected session_id to be populated in streamed chunks")
		}

		// Verify session was created
		session, err := chatRepo.GetSessionByID(context.Background(), userID, lastSessionID)
		if err != nil {
			t.Fatalf("session was not saved in repo: %v", err)
		}
		if !strings.Contains(session.Title, "How do I save") {
			t.Errorf("expected title to be derived from first message, got %s", session.Title)
		}

		// Verify messages were saved: 1 user msg and 1 assistant msg
		msgs, err := chatRepo.FindMessagesBySessionID(context.Background(), userID, lastSessionID)
		if err != nil {
			t.Fatalf("failed to fetch messages: %v", err)
		}
		if len(msgs) != 2 {
			t.Fatalf("expected 2 saved messages (user + assistant), got %d", len(msgs))
		}

		if msgs[0].Role != "user" || msgs[0].Content != "How do I save money?" {
			t.Errorf("incorrect user message content: %+v", msgs[0])
		}

		joinedResponse := strings.Join(receivedChunks, "")
		if msgs[1].Role != "assistant" || msgs[1].Content != joinedResponse {
			t.Errorf("incorrect assistant message content: %+v", msgs[1])
		}
	})

	t.Run("append message to existing session", func(t *testing.T) {
		// Create session manually first
		sessionID := "existing-session-uuid"
		session := &domain.ChatSession{
			ID:        sessionID,
			UserID:    userID,
			Title:     "Old Thread",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		_ = chatRepo.CreateSession(context.Background(), session)
		_ = chatRepo.SaveMessage(context.Background(), &domain.ChatMessage{
			ID:        "msg-1",
			SessionID: sessionID,
			Role:      "user",
			Content:   "Hello",
		})
		_ = chatRepo.SaveMessage(context.Background(), &domain.ChatMessage{
			ID:        "msg-2",
			SessionID: sessionID,
			Role:      "assistant",
			Content:   "Hi there!",
		})

		req := ChatRequestDTO{
			SessionID: sessionID,
			Message:   "Tell me more.",
		}

		err := uc.Execute(context.Background(), userID, req, func(chunk domain.LLMResponseChunk) error {
			return nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Session should now contain 4 messages: user Hello, assistant Hi there, user Tell me more, assistant advice
		msgs, _ := chatRepo.FindMessagesBySessionID(context.Background(), userID, sessionID)
		if len(msgs) != 4 {
			t.Errorf("expected 4 messages in history, got %d", len(msgs))
		}
		if msgs[2].Content != "Tell me more." {
			t.Errorf("expected third message to be 'Tell me more.', got %s", msgs[2].Content)
		}
	})
}

func TestSessionManagementUseCases(t *testing.T) {
	userID := "user-1"
	chatRepo := NewMockChatRepository()

	createUC := NewCreateChatSessionUseCase(chatRepo)
	getUC := NewGetChatSessionsUseCase(chatRepo)
	getMsgsUC := NewGetChatMessagesUseCase(chatRepo)
	deleteUC := NewDeleteChatSessionUseCase(chatRepo)

	t.Run("session management lifecycle", func(t *testing.T) {
		// 1. Create session
		sess, err := createUC.Execute(context.Background(), userID, "Test Conversation")
		if err != nil {
			t.Fatalf("failed to create session: %v", err)
		}
		if sess.Title != "Test Conversation" {
			t.Errorf("expected title to be 'Test Conversation', got %s", sess.Title)
		}

		// 2. Add a message
		msg := &domain.ChatMessage{
			ID:        "m-1",
			SessionID: sess.ID,
			Role:      "user",
			Content:   "Test Content",
			CreatedAt: time.Now(),
		}
		_ = chatRepo.SaveMessage(context.Background(), msg)

		// 3. Get sessions
		list, err := getUC.Execute(context.Background(), userID)
		if err != nil {
			t.Fatalf("failed to get sessions: %v", err)
		}
		if len(list) != 1 || list[0].ID != sess.ID {
			t.Errorf("expected list to contain created session, got %+v", list)
		}

		// 4. Get messages
		msgs, err := getMsgsUC.Execute(context.Background(), userID, sess.ID)
		if err != nil {
			t.Fatalf("failed to get messages: %v", err)
		}
		if len(msgs) != 1 || msgs[0].Content != "Test Content" {
			t.Errorf("expected messages to contain 'Test Content', got %+v", msgs)
		}

		// 5. Delete session
		err = deleteUC.Execute(context.Background(), userID, sess.ID)
		if err != nil {
			t.Fatalf("failed to delete session: %v", err)
		}

		// Verify deletion
		list, _ = getUC.Execute(context.Background(), userID)
		if len(list) != 0 {
			t.Errorf("expected session list to be empty after deletion, got %d items", len(list))
		}
	})
}
