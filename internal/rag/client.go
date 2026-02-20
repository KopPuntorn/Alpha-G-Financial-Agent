package rag

import (
	"context"
	"fmt"

	"github.com/nedpals/supabase-go"
)

// SupabaseClient handles interactions with Supabase pgvector
type SupabaseClient struct {
	client *supabase.Client
}

// SearchResult represents a single document match from semantic search
type SearchResult struct {
	ID         int64                  `json:"id"`
	Content    string                 `json:"content"`
	Metadata   map[string]interface{} `json:"metadata"`
	Similarity float64                `json:"similarity"`
}

// NewSupabaseClient creates a new Supabase client
func NewSupabaseClient(url, key string) *SupabaseClient {
	return &SupabaseClient{
		client: supabase.CreateClient(url, key),
	}
}

// SearchDocuments performs semantic search using the match_financial_docs RPC function
func (c *SupabaseClient) SearchDocuments(ctx context.Context, embedding []float32, threshold float64, count int) ([]SearchResult, error) {
	var results []SearchResult

	err := c.client.DB.Rpc("match_financial_docs", map[string]interface{}{
		"query_embedding": embedding,
		"match_threshold": threshold,
		"match_count":     count,
	}).Execute(&results)

	if err != nil {
		return nil, fmt.Errorf("failed to search documents: %w", err)
	}

	return results, nil
}

// InsertDocument inserts a new document with its embedding into the database
func (c *SupabaseClient) InsertDocument(ctx context.Context, content string, embedding []float32, metadata map[string]interface{}) error {
	var results []interface{}
	err := c.client.DB.From("financial_docs").Insert(map[string]interface{}{
		"content":   content,
		"embedding": embedding,
		"metadata":  metadata,
	}).Execute(&results)

	if err != nil {
		return fmt.Errorf("failed to insert document: %w", err)
	}

	return nil
}
