package handlers

import (
	"net/http"

	"github.com/alpha-g/financial-agent/internal/llm"
	"github.com/labstack/echo/v4"
)

// ChatHandler handles chat requests
type ChatHandler struct {
	llmClient *llm.Client
}

// NewChatHandler creates a new chat handler
func NewChatHandler(llmClient *llm.Client) *ChatHandler {
	return &ChatHandler{
		llmClient: llmClient,
	}
}

// HandleChat processes a chat request
// @Summary Chat with Alpha-G Financial Agent
// @Description Send a financial query and get AI-powered analysis with real-time data
// @Tags chat
// @Accept json
// @Produce json
// @Param request body llm.ChatRequest true "Chat request"
// @Success 200 {object} llm.ChatResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/chat [post]
func (h *ChatHandler) HandleChat(c echo.Context) error {
	var req llm.ChatRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid request format",
		})
	}

	if req.Message == "" {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Message is required",
		})
	}

	// Call Groq LLM
	resp, err := h.llmClient.Chat(c.Request().Context(), req.Message)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: "Failed to process request: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, resp)
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}
