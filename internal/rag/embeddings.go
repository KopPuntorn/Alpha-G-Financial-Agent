package rag

import (
	"context"
	"fmt"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// EmbeddingClient handles embedding generation via Gemini
type EmbeddingClient struct {
	client *genai.Client
	model  *genai.EmbeddingModel
}

// NewEmbeddingClient creates a new embedding client
func NewEmbeddingClient(ctx context.Context, apiKey string) (*EmbeddingClient, error) {
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client for embeddings: %w", err)
	}

	// Use gemini-embedding-001 (3072 dimensions)
	model := client.EmbeddingModel("gemini-embedding-001")

	return &EmbeddingClient{
		client: client,
		model:  model,
	}, nil
}

// GenerateEmbedding generates a vector embedding for a single string
func (c *EmbeddingClient) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	res, err := c.model.EmbedContent(ctx, genai.Text(text))
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	return res.Embedding.Values, nil
}

// GenerateBatchEmbeddings generates embeddings for multiple strings
func (c *EmbeddingClient) GenerateBatchEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	batch := c.model.NewBatch()
	for _, t := range texts {
		batch.AddContent(genai.Text(t))
	}

	res, err := c.model.BatchEmbedContents(ctx, batch)
	if err != nil {
		return nil, fmt.Errorf("failed to generate batch embeddings: %w", err)
	}

	embeddings := make([][]float32, len(res.Embeddings))
	for i, e := range res.Embeddings {
		embeddings[i] = e.Values
	}

	return embeddings, nil
}

// Close closes the underlying Gemini client
func (c *EmbeddingClient) Close() error {
	return c.client.Close()
}
