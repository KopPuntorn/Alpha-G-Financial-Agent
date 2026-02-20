package gemini

import (
	"context"
	"fmt"

	"github.com/alpha-g/financial-agent/internal/rag"
	"github.com/alpha-g/financial-agent/internal/tools"
	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// Client wraps the Gemini API client
type Client struct {
	client    *genai.Client
	model     *genai.GenerativeModel
	av        *tools.AlphaVantageClient
	ragClient *rag.SupabaseClient
	embedder  *rag.EmbeddingClient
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

// NewClient creates a new Gemini client
func NewClient(ctx context.Context, apiKey string, avKey string, supabaseURL string, supabaseKey string) (*Client, error) {
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	model := client.GenerativeModel("gemini-2.0-flash")

	// Define tools
	toolsList := []*genai.Tool{
		{
			FunctionDeclarations: []*genai.FunctionDeclaration{
				{
					Name:        "get_stock_price",
					Description: "Get the current stock price and trading data for a given symbol (e.g., AAPL, TSLA)",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"symbol": {
								Type:        genai.TypeString,
								Description: "The stock symbol to lookup",
							},
						},
						Required: []string{"symbol"},
					},
				},
				{
					Name:        "get_sma",
					Description: "Get the Simple Moving Average (SMA) technical indicator for a symbol",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"symbol": {
								Type:        genai.TypeString,
								Description: "The stock symbol to lookup",
							},
							"interval": {
								Type:        genai.TypeString,
								Description: "Time interval between data points (e.g., daily, weekly, monthly)",
							},
							"time_period": {
								Type:        genai.TypeInteger,
								Description: "Number of data points used to calculate SMA (e.g., 20, 50, 200)",
							},
						},
						Required: []string{"symbol", "interval", "time_period"},
					},
				},
				{
					Name:        "search_knowledge_base",
					Description: "Search the local knowledge base for information from uploaded financial documents and annual reports",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"query": {
								Type:        genai.TypeString,
								Description: "The semantic search query based on the user question",
							},
						},
						Required: []string{"query"},
					},
				},
			},
		},
	}

	model.Tools = toolsList

	embedder, err := rag.NewEmbeddingClient(ctx, apiKey)
	if err != nil {
		return nil, err
	}

	return &Client{
		client:    client,
		model:     model,
		av:        tools.NewAlphaVantageClient(avKey),
		ragClient: rag.NewSupabaseClient(supabaseURL, supabaseKey),
		embedder:  embedder,
	}, nil
}

// Chat sends a message and handles potential function calls
func (c *Client) Chat(ctx context.Context, message string) (*ChatResponse, error) {
	session := c.model.StartChat()

	resp, err := session.SendMessage(ctx, genai.Text(message))
	if err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}

	var toolsUsed []string
	var sources []string

	// Loop to handle potential multiple rounds of function calls
	for {
		if len(resp.Candidates) == 0 {
			return nil, fmt.Errorf("no response candidates returned")
		}

		candidate := resp.Candidates[0]
		part := candidate.Content.Parts[0]

		funcCall, ok := part.(genai.FunctionCall)
		if !ok {
			// No more function calls, extract final text
			var responseText string
			for _, p := range candidate.Content.Parts {
				if textPart, ok := p.(genai.Text); ok {
					responseText += string(textPart)
				}
			}
			return &ChatResponse{
				Response:  responseText,
				Sources:   sources,
				ToolsUsed: toolsUsed,
				Metadata: map[string]interface{}{
					"token_count": resp.UsageMetadata,
				},
			}, nil
		}

		// Handle function call
		toolsUsed = append(toolsUsed, funcCall.Name)
		var funcResult interface{}

		switch funcCall.Name {
		case "get_stock_price":
			symbol := funcCall.Args["symbol"].(string)
			funcResult, err = c.av.GetStockPrice(symbol)
		case "get_sma":
			symbol := funcCall.Args["symbol"].(string)
			interval := funcCall.Args["interval"].(string)
			timePeriod := int(funcCall.Args["time_period"].(float64))
			funcResult, err = c.av.GetSMA(symbol, interval, timePeriod)
		case "search_knowledge_base":
			query := funcCall.Args["query"].(string)
			// 1. Generate embedding for the query
			embedding, embedErr := c.embedder.GenerateEmbedding(ctx, query)
			if embedErr != nil {
				err = embedErr
			} else {
				// 2. Search Supabase
				results, searchErr := c.ragClient.SearchDocuments(ctx, embedding, 0.5, 3)
				if searchErr != nil {
					err = searchErr
				} else {
					funcResult = results
					// Add sources for transparency
					for _, r := range results {
						if source, ok := r.Metadata["source"].(string); ok {
							sources = append(sources, source)
						}
					}
				}
			}
		default:
			return nil, fmt.Errorf("unknown function call: %s", funcCall.Name)
		}

		if err != nil {
			return nil, fmt.Errorf("failed to execute tool %s: %w", funcCall.Name, err)
		}

		// Send function response back to Gemini
		resp, err = session.SendMessage(ctx, genai.FunctionResponse{
			Name:     funcCall.Name,
			Response: map[string]interface{}{"result": funcResult},
		})
		if err != nil {
			return nil, fmt.Errorf("failed to send function response: %w", err)
		}
	}
}

// Search performs semantic search using the local knowledge base
func (c *Client) Search(ctx context.Context, query string, threshold float64, count int) ([]rag.SearchResult, error) {
	// 1. Generate embedding for the query
	embedding, err := c.embedder.GenerateEmbedding(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	// 2. Search Supabase
	results, err := c.ragClient.SearchDocuments(ctx, embedding, threshold, count)
	if err != nil {
		return nil, fmt.Errorf("failed to search documents: %w", err)
	}

	return results, nil
}

// InsertDocument inserts a single document into the knowledge base
func (c *Client) InsertDocument(ctx context.Context, content string, metadata map[string]interface{}) error {
	// 1. Generate embedding
	embedding, err := c.embedder.GenerateEmbedding(ctx, content)
	if err != nil {
		return fmt.Errorf("failed to generate embedding: %w", err)
	}

	// 2. Insert into Supabase
	err = c.ragClient.InsertDocument(ctx, content, embedding, metadata)
	if err != nil {
		return fmt.Errorf("failed to insert document: %w", err)
	}

	return nil
}

// ProcessPDF process a PDF file and stores it in the knowledge base
func (c *Client) ProcessPDF(ctx context.Context, path string, metadata map[string]interface{}) error {
	// 1. Extract text
	text, err := rag.ExtractTextFromPDF(path)
	if err != nil {
		return err
	}

	// 2. Chunk text
	chunks := rag.ChunkText(text, 1000, 200)

	// 3. Generate embeddings and insert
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

// Close closes the Gemini client
func (c *Client) Close() error {
	if c.embedder != nil {
		c.embedder.Close()
	}
	return c.client.Close()
}
