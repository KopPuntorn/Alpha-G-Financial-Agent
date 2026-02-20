package config

import (
	"os"
	"testing"
)

func TestLoad_MissingGeminiKey(t *testing.T) {
	// Clear any existing env vars
	os.Unsetenv("GEMINI_API_KEY")
	os.Unsetenv("GROQ_API_KEY")

	// Prevent .env loading by setting required vars explicitly
	_, err := Load()
	if err == nil {
		t.Fatal("expected error when GEMINI_API_KEY is missing")
	}
}

func TestLoad_MissingGroqKey(t *testing.T) {
	os.Setenv("GEMINI_API_KEY", "test-gemini-key")
	os.Unsetenv("GROQ_API_KEY")
	defer os.Unsetenv("GEMINI_API_KEY")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error when GROQ_API_KEY is missing")
	}
}

func TestLoad_Success(t *testing.T) {
	os.Setenv("GEMINI_API_KEY", "test-gemini-key")
	os.Setenv("GROQ_API_KEY", "test-groq-key")
	os.Setenv("ALPHA_VANTAGE_API_KEY", "test-av-key")
	os.Setenv("SUPABASE_URL", "https://test.supabase.co")
	os.Setenv("SUPABASE_KEY", "test-sb-key")
	os.Setenv("PORT", "9090")
	defer func() {
		os.Unsetenv("GEMINI_API_KEY")
		os.Unsetenv("GROQ_API_KEY")
		os.Unsetenv("ALPHA_VANTAGE_API_KEY")
		os.Unsetenv("SUPABASE_URL")
		os.Unsetenv("SUPABASE_KEY")
		os.Unsetenv("PORT")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.GeminiAPIKey != "test-gemini-key" {
		t.Errorf("expected GeminiAPIKey=test-gemini-key, got %s", cfg.GeminiAPIKey)
	}
	if cfg.GroqAPIKey != "test-groq-key" {
		t.Errorf("expected GroqAPIKey=test-groq-key, got %s", cfg.GroqAPIKey)
	}
	if cfg.Port != "9090" {
		t.Errorf("expected Port=9090, got %s", cfg.Port)
	}
}

func TestGetEnv_Default(t *testing.T) {
	os.Unsetenv("TEST_NONEXISTENT_VAR")
	result := getEnv("TEST_NONEXISTENT_VAR", "default-val")
	if result != "default-val" {
		t.Errorf("expected default-val, got %s", result)
	}
}

func TestGetEnv_Override(t *testing.T) {
	os.Setenv("TEST_EXISTING_VAR", "real-val")
	defer os.Unsetenv("TEST_EXISTING_VAR")

	result := getEnv("TEST_EXISTING_VAR", "default-val")
	if result != "real-val" {
		t.Errorf("expected real-val, got %s", result)
	}
}
