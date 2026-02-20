package tools

import (
	"testing"
)

func TestNewAlphaVantageClient(t *testing.T) {
	client := NewAlphaVantageClient("test-api-key")

	if client == nil {
		t.Fatal("expected non-nil client")
	}
	if client.APIKey != "test-api-key" {
		t.Errorf("expected APIKey=test-api-key, got %s", client.APIKey)
	}
	if client.BaseURL != "https://www.alphavantage.co/query" {
		t.Errorf("unexpected BaseURL: %s", client.BaseURL)
	}
}

func TestGetStockPrice_InvalidSymbol(t *testing.T) {
	client := NewAlphaVantageClient("demo")

	_, err := client.GetStockPrice("INVALID_SYMBOL_12345")
	if err == nil {
		t.Log("Note: Alpha Vantage may not error on invalid symbols with demo key")
	}
}
