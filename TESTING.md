# Quick Test Guide for Alpha-G Financial Agent

## Prerequisites

Before running tests, you need to set up your API keys:

1. **Get Gemini API Key**:
   - Go to [Google AI Studio](https://ai.google.dev/)
   - Click "Get API key"
   - Create a new API key (free tier: 15 RPM)

2. **Create `.env` file**:
   ```bash
   cp .env.example .env
   ```

3. **Edit `.env` and add your Gemini API key**:
   ```
   GEMINI_API_KEY=your-actual-api-key-here
   PORT=8080
   GIN_MODE=debug
   ```

## Running the Server

### Option 1: Run with Go (Development)

```bash
# Download dependencies (if not already done)
go mod download

# Run the server
go run cmd/server/main.go
```

### Option 2: Run with Docker Compose

```bash
# Build and start the container
docker-compose up --build

# Or run in background
docker-compose up -d
```

## Testing the API

### 1. Health Check

```bash
curl http://localhost:8080/health
```

**Expected Response:**
```json
{
  "status": "healthy",
  "service": "Alpha-G Financial Agent",
  "version": "1.0.0"
}
```

### 2. Test Chat with Real-Time Stock Data

```bash
curl -X POST http://localhost:8080/api/chat \
  -H "Content-Type: application/json" \
  -d "{\"message\": \"What is the current stock price of AAPL?\"}"
```

**Expected Response:**
```json
{
  "response": "Based on the latest data from Google Search, Apple Inc. (AAPL) is currently trading at...",
  "sources": [
    "https://www.google.com/finance/quote/AAPL:NASDAQ",
    ...
  ],
  "metadata": {
    "token_count": {...}
  }
}
```

### 3. Test Financial Analysis

```bash
curl -X POST http://localhost:8080/api/chat \
  -H "Content-Type: application/json" \
  -d "{\"message\": \"Analyze Tesla performance this week\"}"
```

### 4. Test News Query

```bash
curl -X POST http://localhost:8080/api/chat \
  -H "Content-Type: application/json" \
  -d "{\"message\": \"What are the latest news about Microsoft?\"}"
```

## What to Look For

✅ **Search Grounding Working**: Response includes `sources` array with Google Search URLs

✅ **Real-Time Data**: Information is current (not outdated training data)

✅ **Financial Context**: AI responds as a financial analyst

## Troubleshooting

**Error: "GEMINI_API_KEY is required"**
- Make sure you created `.env` file and added your API key

**Error: "Failed to create Gemini client"**
- Check if your API key is valid
- Ensure you have internet connection

**Error: "Failed to generate content"**
- Check Gemini API rate limits (15 RPM on free tier)
- Wait a moment and try again

## Next Steps

Once Phase 01 is working:
- **Phase 02**: Add Alpha Vantage integration for technical indicators
- **Phase 03**: Implement RAG with Supabase for document analysis
- **Phase 04**: Create Telegram bot for automated alerts
