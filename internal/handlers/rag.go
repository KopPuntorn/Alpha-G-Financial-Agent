package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/alpha-g/financial-agent/internal/llm"
	"github.com/labstack/echo/v4"
)

// RAGHandler handles RAG operations
type RAGHandler struct {
	llmClient *llm.Client
}

// NewRAGHandler creates a new RAG handler
func NewRAGHandler(llmClient *llm.Client) *RAGHandler {
	return &RAGHandler{
		llmClient: llmClient,
	}
}

// SearchRequest represents a semantic search request
type SearchRequest struct {
	Query     string  `json:"query"`
	Threshold float64 `json:"threshold"`
	Count     int     `json:"count"`
}

// HandleSearch processes a semantic search request
func (h *RAGHandler) HandleSearch(c echo.Context) error {
	var req SearchRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid request format",
		})
	}

	if req.Query == "" {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Query is required",
		})
	}

	if req.Threshold == 0 {
		req.Threshold = 0.5
	}
	if req.Count == 0 {
		req.Count = 3
	}

	results, err := h.llmClient.Search(c.Request().Context(), req.Query, req.Threshold, req.Count)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: "Failed to search documents: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, results)
}

// HandleUpload processes a PDF upload and stores it in the knowledge base
func (h *RAGHandler) HandleUpload(c echo.Context) error {
	// 1. Get file
	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "File is required",
		})
	}

	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	// 2. Save temporary file
	tempDir := os.TempDir()
	tempPath := filepath.Join(tempDir, file.Filename)
	dst, err := os.Create(tempPath)
	if err != nil {
		return err
	}
	defer func() {
		dst.Close()
		os.Remove(tempPath)
	}()

	if _, err = io.Copy(dst, src); err != nil {
		return err
	}
	dst.Close() // Close before processing

	// 3. Process PDF
	metadata := map[string]interface{}{
		"source": file.Filename,
	}
	if err := h.llmClient.ProcessPDF(c.Request().Context(), tempPath, metadata); err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: fmt.Sprintf("Failed to process PDF %s: %v", file.Filename, err),
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message":  "PDF processed and stored successfully",
		"filename": file.Filename,
	})
}
