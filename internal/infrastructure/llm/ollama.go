package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mono-backend/internal/domain"
	"net/http"
	"sync"
	"time"
)

type ollamaChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ollamaChatRequest struct {
	Model    string              `json:"model"`
	Messages []ollamaChatMessage `json:"messages"`
	Stream   bool                `json:"stream"`
}

type ollamaChatResponseChunk struct {
	Model     string            `json:"model"`
	CreatedAt time.Time         `json:"created_at"`
	Message   ollamaChatMessage `json:"message"`
	Done      bool              `json:"done"`
}

type OllamaLLMService struct {
	mu           sync.RWMutex
	baseURL      string
	defaultModel string
	httpClient   *http.Client
}

func NewOllamaLLMService(baseURL, defaultModel string) domain.LLMService {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	if defaultModel == "" {
		defaultModel = "llama3"
	}
	return &OllamaLLMService{
		baseURL:      baseURL,
		defaultModel: defaultModel,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (s *OllamaLLMService) SetDefaultModel(model string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.defaultModel = model
}

func (s *OllamaLLMService) GetDefaultModel() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.defaultModel
}

func (s *OllamaLLMService) SetBaseURL(url string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.baseURL = url
}

func (s *OllamaLLMService) GetBaseURL() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.baseURL
}

func (s *OllamaLLMService) ChatStream(ctx context.Context, req domain.LLMChatRequest, onChunk func(chunk domain.LLMResponseChunk) error) error {
	s.mu.RLock()
	baseURL := s.baseURL
	defaultModel := s.defaultModel
	s.mu.RUnlock()

	modelName := req.Model
	if modelName == "" {
		modelName = defaultModel
	}

	ollamaReq := ollamaChatRequest{
		Model:  modelName,
		Stream: true,
	}
	for _, m := range req.Messages {
		ollamaReq.Messages = append(ollamaReq.Messages, ollamaChatMessage{
			Role:    m.Role,
			Content: m.Content,
		})
	}

	jsonData, err := json.Marshal(ollamaReq)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/api/chat", baseURL)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(jsonData))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to connect to Ollama at %s: %w", baseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("ollama returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	decoder := json.NewDecoder(resp.Body)
	for {
		var chunk ollamaChatResponseChunk
		if err := decoder.Decode(&chunk); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return err
		}

		outChunk := domain.LLMResponseChunk{
			Content: chunk.Message.Content,
			Done:    chunk.Done,
		}

		if err := onChunk(outChunk); err != nil {
			return err
		}

		if chunk.Done {
			break
		}
	}

	return nil
}
