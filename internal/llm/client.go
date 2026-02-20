package llm

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/alpha-g/financial-agent/internal/rag"
	"github.com/alpha-g/financial-agent/internal/tools"
	openai "github.com/sashabaranov/go-openai"
)

// Client wraps the Groq LLM via OpenAI-compatible API
type Client struct {
	client        *openai.Client
	model         string
	fallbackModel string
	av            *tools.AlphaVantageClient
	ragClient     *rag.SupabaseClient
	embedder      *rag.EmbeddingClient
}

// ChatRequest represents a user query
type ChatRequest struct {
	Message string `json:"message"`
}

// ChatResponse represents the AI response
type ChatResponse struct {
	Response  string                 `json:"response"`
	Sources   []string               `json:"sources,omitempty"`
	ToolsUsed []string               `json:"tools_used,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// NewClient creates a new LLM client using Groq
func NewClient(groqAPIKey string, avKey string, supabaseURL string, supabaseKey string, geminiAPIKey string) (*Client, error) {
	// Configure OpenAI client to point to Groq
	config := openai.DefaultConfig(groqAPIKey)
	config.BaseURL = "https://api.groq.com/openai/v1"

	client := openai.NewClientWithConfig(config)

	// Initialize embedding client (still uses Gemini)
	ctx := context.Background()
	embedder, err := rag.NewEmbeddingClient(ctx, geminiAPIKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create embedding client: %w", err)
	}

	return &Client{
		client:        client,
		model:         "llama-3.3-70b-specdec",
		fallbackModel: "llama-3.1-8b-instant",
		av:            tools.NewAlphaVantageClient(avKey),
		ragClient:     rag.NewSupabaseClient(supabaseURL, supabaseKey),
		embedder:      embedder,
	}, nil
}

// toolDefinitions returns the function definitions for the LLM
func (c *Client) toolDefinitions() []openai.Tool {
	return []openai.Tool{
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "get_stock_price",
				Description: "Get the current stock price and trading data for a given symbol (e.g., AAPL, TSLA)",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"symbol": map[string]interface{}{
							"type":        "string",
							"description": "The stock symbol to lookup",
						},
					},
					"required": []string{"symbol"},
				},
			},
		},
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "get_sma",
				Description: "Get the Simple Moving Average (SMA) technical indicator for a symbol",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"symbol": map[string]interface{}{
							"type":        "string",
							"description": "The stock symbol to lookup",
						},
						"interval": map[string]interface{}{
							"type":        "string",
							"description": "Time interval between data points (e.g., daily, weekly, monthly)",
						},
						"time_period": map[string]interface{}{
							"type":        "integer",
							"description": "Number of data points used to calculate SMA (e.g., 20, 50, 200)",
						},
					},
					"required": []string{"symbol", "interval", "time_period"},
				},
			},
		},
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "search_knowledge_base",
				Description: "Search the local knowledge base for information from uploaded financial documents and annual reports",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"query": map[string]interface{}{
							"type":        "string",
							"description": "The semantic search query based on the user question",
						},
					},
					"required": []string{"query"},
				},
			},
		},
	}
}

// Chat sends a message and handles potential function calls
func (c *Client) Chat(ctx context.Context, message string) (*ChatResponse, error) {
	messages := []openai.ChatCompletionMessage{
		{
			Role:    openai.ChatMessageRoleSystem,
			Content: "You are Alpha-G, an AI-powered financial analysis agent. You can look up real-time stock prices, calculate technical indicators like SMA, and search a knowledge base of financial documents. Provide clear, insightful financial analysis. Respond in the same language the user uses.",
		},
		{
			Role:    openai.ChatMessageRoleUser,
			Content: message,
		},
	}

	var toolsUsed []string
	var sources []string

	// Loop to handle potential multiple rounds of function calls
	for {
		resp, err := c.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
			Model:    c.model,
			Messages: messages,
			Tools:    c.toolDefinitions(),
		})
		if err != nil {
			// Fallback: if function calling fails, retry with smaller model without tools
			fallbackResp, fallbackErr := c.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
				Model:    c.fallbackModel,
				Messages: messages,
			})
			if fallbackErr != nil {
				return nil, fmt.Errorf("failed to send message: %w (original error: %v)", fallbackErr, err)
			}
			if len(fallbackResp.Choices) == 0 {
				return nil, fmt.Errorf("no response choices returned")
			}
			return &ChatResponse{
				Response:  fallbackResp.Choices[0].Message.Content,
				ToolsUsed: toolsUsed,
				Metadata: map[string]interface{}{
					"model":             c.model,
					"fallback":          true,
					"prompt_tokens":     fallbackResp.Usage.PromptTokens,
					"completion_tokens": fallbackResp.Usage.CompletionTokens,
				},
			}, nil
		}

		if len(resp.Choices) == 0 {
			return nil, fmt.Errorf("no response choices returned")
		}

		choice := resp.Choices[0]

		// If no tool calls, return the final response
		if len(choice.Message.ToolCalls) == 0 {
			return &ChatResponse{
				Response:  choice.Message.Content,
				Sources:   sources,
				ToolsUsed: toolsUsed,
				Metadata: map[string]interface{}{
					"model":             c.model,
					"prompt_tokens":     resp.Usage.PromptTokens,
					"completion_tokens": resp.Usage.CompletionTokens,
				},
			}, nil
		}

		// Add assistant message with tool calls
		messages = append(messages, choice.Message)

		// Process each tool call
		for _, toolCall := range choice.Message.ToolCalls {
			toolsUsed = append(toolsUsed, toolCall.Function.Name)

			var args map[string]interface{}
			if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
				return nil, fmt.Errorf("failed to parse tool arguments: %w", err)
			}

			var funcResult interface{}
			var funcErr error

			switch toolCall.Function.Name {
			case "get_stock_price":
				symbol, ok := args["symbol"].(string)
				if !ok {
					funcErr = fmt.Errorf("invalid or missing 'symbol' argument")
				} else {
					funcResult, funcErr = c.av.GetStockPrice(symbol)
				}
			case "get_sma":
				symbol, ok1 := args["symbol"].(string)
				interval, ok2 := args["interval"].(string)
				timePeriodFloat, ok3 := args["time_period"].(float64)
				if !ok1 || !ok2 || !ok3 {
					funcErr = fmt.Errorf("invalid or missing arguments for get_sma")
				} else {
					funcResult, funcErr = c.av.GetSMA(symbol, interval, int(timePeriodFloat))
				}
			case "search_knowledge_base":
				query, ok := args["query"].(string)
				if !ok {
					funcErr = fmt.Errorf("invalid or missing 'query' argument")
				} else {
					embedding, embedErr := c.embedder.GenerateEmbedding(ctx, query)
					if embedErr != nil {
						funcErr = embedErr
					} else {
						results, searchErr := c.ragClient.SearchDocuments(ctx, embedding, 0.5, 3)
						if searchErr != nil {
							funcErr = searchErr
						} else {
							funcResult = results
							for _, r := range results {
								if source, ok := r.Metadata["source"].(string); ok {
									sources = append(sources, source)
								}
							}
						}
					}
				}
			default:
				funcErr = fmt.Errorf("unknown function: %s", toolCall.Function.Name)
			}

			if funcErr != nil {
				return nil, fmt.Errorf("failed to execute tool %s: %w", toolCall.Function.Name, funcErr)
			}

			resultJSON, _ := json.Marshal(funcResult)
			messages = append(messages, openai.ChatCompletionMessage{
				Role:       openai.ChatMessageRoleTool,
				Content:    string(resultJSON),
				ToolCallID: toolCall.ID,
			})
		}
	}
}

// Search performs semantic search using the local knowledge base
func (c *Client) Search(ctx context.Context, query string, threshold float64, count int) ([]rag.SearchResult, error) {
	embedding, err := c.embedder.GenerateEmbedding(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}
	return c.ragClient.SearchDocuments(ctx, embedding, threshold, count)
}

// InsertDocument inserts a single document into the knowledge base
func (c *Client) InsertDocument(ctx context.Context, content string, metadata map[string]interface{}) error {
	embedding, err := c.embedder.GenerateEmbedding(ctx, content)
	if err != nil {
		return fmt.Errorf("failed to generate embedding: %w", err)
	}
	return c.ragClient.InsertDocument(ctx, content, embedding, metadata)
}

// ProcessPDF processes a PDF file and stores it in the knowledge base
func (c *Client) ProcessPDF(ctx context.Context, path string, metadata map[string]interface{}) error {
	text, err := rag.ExtractTextFromPDF(path)
	if err != nil {
		return err
	}

	chunks := rag.ChunkText(text, 1000, 200)

	for i, chunk := range chunks {
		chunkMetadata := make(map[string]interface{})
		for k, v := range metadata {
			chunkMetadata[k] = v
		}
		chunkMetadata["chunk_index"] = i

		if err := c.InsertDocument(ctx, chunk, chunkMetadata); err != nil {
			return fmt.Errorf("failed to process chunk %d: %w", i, err)
		}
	}

	return nil
}

// Close closes the underlying clients
func (c *Client) Close() error {
	if c.embedder != nil {
		c.embedder.Close()
	}
	return nil
}
