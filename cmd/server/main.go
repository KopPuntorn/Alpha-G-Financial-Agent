package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alpha-g/financial-agent/internal/config"
	"github.com/alpha-g/financial-agent/internal/handlers"
	"github.com/alpha-g/financial-agent/internal/llm"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize LLM client (Groq for chat, Gemini for embeddings)
	llmClient, err := llm.NewClient(cfg.GroqAPIKey, cfg.AlphaVantageAPIKey, cfg.SupabaseURL, cfg.SupabaseKey, cfg.GeminiAPIKey)
	if err != nil {
		log.Fatalf("Failed to initialize LLM client: %v", err)
	}
	defer llmClient.Close()

	// Initialize handlers
	chatHandler := handlers.NewChatHandler(llmClient)
	ragHandler := handlers.NewRAGHandler(llmClient)

	// Setup Echo
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:  []string{"*"},
		AllowMethods:  []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:  []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
		ExposeHeaders: []string{echo.HeaderContentLength},
	}))

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "healthy",
			"service": "Alpha-G Financial Agent",
			"version": "1.0.0",
		})
	})

	// Serve frontend
	e.Static("/static", "web/static")
	e.File("/", "web/index.html")

	// API routes
	api := e.Group("/api")
	{
		api.POST("/chat", chatHandler.HandleChat)
		api.POST("/search", ragHandler.HandleSearch)
		api.POST("/upload", ragHandler.HandleUpload)
	}

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Port)
	go func() {
		log.Printf("🚀 Alpha-G Financial Agent starting on %s", addr)
		log.Printf("📊 Chat: Groq (llama-3.3-70b-specdec) | Embeddings: Gemini (gemini-embedding-001)")
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			e.Logger.Fatal("shutting down the server")
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		e.Logger.Fatal(err)
	}

	log.Println("✅ Server exited properly")
}
