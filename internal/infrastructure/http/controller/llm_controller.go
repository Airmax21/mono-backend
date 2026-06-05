package controller

import (
	"encoding/json"
	"fmt"
	"mono-backend/internal/app/query/llm"
	"mono-backend/internal/domain"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LLMController struct {
	chatUseCase          *llm.ChatStreamUseCase
	analyzeUseCase       *llm.AnalyzeFinanceUseCase
	getSessionsUseCase   *llm.GetChatSessionsUseCase
	getMessagesUseCase   *llm.GetChatMessagesUseCase
	createSessionUseCase *llm.CreateChatSessionUseCase
	deleteSessionUseCase *llm.DeleteChatSessionUseCase
	llmService           domain.LLMService
}

func NewLLMController(
	chatUseCase *llm.ChatStreamUseCase,
	analyzeUseCase *llm.AnalyzeFinanceUseCase,
	getSessionsUseCase *llm.GetChatSessionsUseCase,
	getMessagesUseCase *llm.GetChatMessagesUseCase,
	createSessionUseCase *llm.CreateChatSessionUseCase,
	deleteSessionUseCase *llm.DeleteChatSessionUseCase,
	llmService domain.LLMService,
) *LLMController {
	return &LLMController{
		chatUseCase:          chatUseCase,
		analyzeUseCase:       analyzeUseCase,
		getSessionsUseCase:   getSessionsUseCase,
		getMessagesUseCase:   getMessagesUseCase,
		createSessionUseCase: createSessionUseCase,
		deleteSessionUseCase: deleteSessionUseCase,
		llmService:           llmService,
	}
}

func (ctrl *LLMController) getUserID(c *gin.Context) (string, bool) {
	val, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Unauthorized: missing user context",
		})
		return "", false
	}
	userID, ok := val.(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Unauthorized: invalid user ID format",
		})
		return "", false
	}
	return userID, true
}

// ChatStream godoc
// @Summary      Chat with LLM (Streaming & Persistent)
// @Description  Send a chat prompt to a persistent chat session (auto-creates if session_id is empty) and stream the response back using Server-Sent Events (SSE)
// @Tags         llm
// @Accept       json
// @Produce      text/event-stream
// @Param        request  body      llm.ChatRequestDTO  true  "Chat Request DTO"
// @Success      200      {string}  string              "SSE stream chunks starting with 'data: '"
// @Failure      400      {object}  map[string]interface{}
// @Failure      401      {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /llm/chat [post]
func (ctrl *LLMController) ChatStream(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	var req llm.ChatRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Input validation failed: " + err.Error(),
		})
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Transfer-Encoding", "chunked")

	err := ctrl.chatUseCase.Execute(c.Request.Context(), userID, req, func(chunk domain.LLMResponseChunk) error {
		chunkBytes, err := json.Marshal(chunk)
		if err != nil {
			return err
		}

		_, err = fmt.Fprintf(c.Writer, "data: %s\n\n", string(chunkBytes))
		if err != nil {
			return err
		}

		c.Writer.Flush()
		return nil
	})

	if err != nil {
		_, _ = fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", err.Error())
		c.Writer.Flush()
	}
}

// GetSessions godoc
// @Summary      Get list of chat sessions
// @Description  Retrieve a chronological list of chat sessions/threads for the user.
// @Tags         llm
// @Produce      json
// @Success      200      {array}   domain.ChatSession
// @Failure      401      {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /llm/sessions [get]
func (ctrl *LLMController) GetSessions(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	sessions, err := ctrl.getSessionsUseCase.Execute(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, sessions)
}

// GetMessages godoc
// @Summary      Get message history for a session
// @Description  Retrieve all bubble messages (user and assistant messages) inside a specific session.
// @Tags         llm
// @Produce      json
// @Param        id       path      string  true  "Session ID"
// @Success      200      {array}   domain.ChatMessage
// @Failure      400      {object}  map[string]interface{}
// @Failure      401      {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /llm/sessions/{id}/messages [get]
func (ctrl *LLMController) GetMessages(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	sessionID := c.Param("id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Session ID is required",
		})
		return
	}

	messages, err := ctrl.getMessagesUseCase.Execute(c.Request.Context(), userID, sessionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, messages)
}

type CreateSessionDTO struct {
	Title string `json:"title"`
}

// CreateSession godoc
// @Summary      Create a new chat session manually
// @Description  Create a new empty chat session/thread with an optional title.
// @Tags         llm
// @Accept       json
// @Produce      json
// @Param        request  body      CreateSessionDTO  true  "Create Session Request"
// @Success      200      {object}  domain.ChatSession
// @Failure      400      {object}  map[string]interface{}
// @Failure      401      {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /llm/sessions [post]
func (ctrl *LLMController) CreateSession(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	var req CreateSessionDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	session, err := ctrl.createSessionUseCase.Execute(c.Request.Context(), userID, req.Title)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, session)
}

// DeleteSession godoc
// @Summary      Delete a chat session
// @Description  Delete a specific chat session and all messages cascading from it.
// @Tags         llm
// @Produce      json
// @Param        id       path      string  true  "Session ID"
// @Success      200      {object}  map[string]interface{}
// @Failure      400      {object}  map[string]interface{}
// @Failure      401      {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /llm/sessions/{id} [delete]
func (ctrl *LLMController) DeleteSession(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	sessionID := c.Param("id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Session ID is required",
		})
		return
	}

	err := ctrl.deleteSessionUseCase.Execute(c.Request.Context(), userID, sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Chat session and message bubbles deleted successfully",
	})
}

// AnalyzeFinance godoc
// @Summary      Analyze personal finance (Streaming)
// @Description  Gather wallets and transactions in a date range to analyze financial habits and provide saving tips, streamed using SSE
// @Tags         llm
// @Produce      text/event-stream
// @Param        startDate  query     string  false  "Start date filter (YYYY-MM-DD)"
// @Param        endDate    query     string  false  "End date filter (YYYY-MM-DD)"
// @Param        model      query     string  false  "Override LLM model"
// @Success      200    {string}  string         "SSE stream chunks starting with 'data: '"
// @Failure      401    {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /llm/analyze [post]
func (ctrl *LLMController) AnalyzeFinance(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	startDate := c.Query("startDate")
	endDate := c.Query("endDate")
	modelOverride := c.Query("model")

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Transfer-Encoding", "chunked")

	err := ctrl.analyzeUseCase.Execute(c.Request.Context(), userID, startDate, endDate, modelOverride, func(chunk domain.LLMResponseChunk) error {
		chunkBytes, err := json.Marshal(chunk)
		if err != nil {
			return err
		}

		_, err = fmt.Fprintf(c.Writer, "data: %s\n\n", string(chunkBytes))
		if err != nil {
			return err
		}

		c.Writer.Flush()
		return nil
	})

	if err != nil {
		_, _ = fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", err.Error())
		c.Writer.Flush()
	}
}

type UpdateLLMConfigDTO struct {
	DefaultModel string `json:"default_model"`
	BaseURL      string `json:"base_url"`
}

// UpdateConfig godoc
// @Summary      Update LLM runtime config
// @Description  Change LLM base URL and default model at runtime without server restart
// @Tags         llm
// @Accept       json
// @Produce      json
// @Param        config  body      UpdateLLMConfigDTO  true  "LLM Config DTO"
// @Success      200     {object}  map[string]interface{}
// @Failure      400     {object}  map[string]interface{}
// @Failure      401     {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /llm/config [put]
func (ctrl *LLMController) UpdateConfig(c *gin.Context) {
	var dto UpdateLLMConfigDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Input validation failed: " + err.Error(),
		})
		return
	}

	if dto.DefaultModel != "" {
		ctrl.llmService.SetDefaultModel(dto.DefaultModel)
	}
	if dto.BaseURL != "" {
		ctrl.llmService.SetBaseURL(dto.BaseURL)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "LLM configuration updated successfully",
		"data": gin.H{
			"default_model": ctrl.llmService.GetDefaultModel(),
			"base_url":      ctrl.llmService.GetBaseURL(),
		},
	})
}

// GetConfig godoc
// @Summary      Get LLM runtime config
// @Description  Retrieve current active default model and base URL for LLM
// @Tags         llm
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /llm/config [get]
func (ctrl *LLMController) GetConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"default_model": ctrl.llmService.GetDefaultModel(),
			"base_url":      ctrl.llmService.GetBaseURL(),
		},
	})
}
