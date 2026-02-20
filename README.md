# Alpha-G Financial Agent 🚀

AI-Powered Financial Analysis Platform with real-time stock data, semantic document search, and intelligent chat powered by LLMs.

![Go](https://img.shields.io/badge/Go-1.24-00ADD8?style=flat-square&logo=go)
![Groq](https://img.shields.io/badge/LLM-Groq_Llama_3.3-F55036?style=flat-square)
![Gemini](https://img.shields.io/badge/Embeddings-Gemini-4285F4?style=flat-square&logo=google)
![Supabase](https://img.shields.io/badge/Vector_DB-Supabase_pgvector-3ECF8E?style=flat-square&logo=supabase)
![License](https://img.shields.io/badge/License-MIT-yellow?style=flat-square)

## ✨ Features

- **🤖 AI Chat with Function Calling** — Natural language financial Q&A with automatic tool invocation
- **📊 Real-time Stock Data** — Live prices and SMA technical indicators via Alpha Vantage API
- **📄 RAG Pipeline** — Upload PDFs, generate embeddings, and perform semantic search
- **🔗 Multi-LLM Architecture** — Groq (Llama 3.3) for chat, Google Gemini for embeddings
- **🎨 Modern Web UI** — Dark-mode glassmorphism interface with responsive design
- **⚡ Automatic Fallback** — Graceful degradation when rate limits are hit

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────┐
│                    Frontend (Web UI)                 │
│              HTML / CSS / JavaScript                 │
└──────────────────────┬──────────────────────────────┘
                       │ HTTP
┌──────────────────────▼──────────────────────────────┐
│                  Echo HTTP Server                    │
│            cmd/server/main.go                        │
├─────────────┬────────────┬──────────────────────────┤
│  /api/chat  │ /api/search│ /api/upload              │
└──────┬──────┴─────┬──────┴──────┬───────────────────┘
       │            │             │
┌──────▼──────┐ ┌───▼────────┐ ┌──▼──────────────────┐
│  LLM Client │ │  Embedder  │ │  PDF Processor       │
│  (Groq)     │ │  (Gemini)  │ │  Extract → Chunk     │
│             │ │            │ │  → Embed → Store     │
│ Function    │ └───┬────────┘ └──────────────────────┘
│ Calling     │     │
│ ┌─────────┐ │ ┌───▼────────────────┐
│ │Stock API│ │ │  Supabase (pgvector)│
│ │Alpha V. │ │ │  Vector Search      │
│ └─────────┘ │ └────────────────────┘
└─────────────┘
```

## 📁 Project Structure

```
alpha-g-financial-agent/
├── cmd/server/              # Application entry point
│   └── main.go
├── internal/
│   ├── config/              # Environment configuration
│   ├── llm/                 # Groq LLM client (OpenAI-compatible)
│   ├── rag/                 # RAG pipeline
│   │   ├── client.go        # Supabase pgvector client
│   │   ├── embeddings.go    # Gemini embedding generation
│   │   └── pdf.go           # PDF extraction & chunking
│   ├── handlers/            # HTTP request handlers
│   │   ├── chat.go          # Chat endpoint
│   │   └── rag.go           # Search & upload endpoints
│   └── tools/               # External API integrations
│       └── alphavantage.go  # Stock data API
├── web/                     # Frontend UI
│   ├── index.html
│   └── static/
│       ├── style.css
│       └── app.js
├── bruno/                   # API testing collection
├── docker-compose.yml       # Container orchestration
├── Dockerfile
├── .env.example             # Environment template
└── README.md
```

## 🚀 Quick Start

### Prerequisites

- [Go 1.24+](https://go.dev/dl/)
- [Groq API Key](https://console.groq.com/keys) (free tier available)
- [Google Gemini API Key](https://aistudio.google.com/apikey)
- [Alpha Vantage API Key](https://www.alphavantage.co/support/#api-key) (free)
- [Supabase Project](https://supabase.com/) with pgvector extension

### 1. Clone & Configure

```bash
git clone https://github.com/KopPuntorn/Alpha-G-Financial-Agent.git
cd Alpha-G-Financial-Agent
cp .env.example .env
# Edit .env with your API keys
```

### 2. Setup Supabase

Run these SQL commands in your Supabase SQL editor:
 
```sql
-- Enable pgvector
create extension if not exists vector;

-- Create documents table
create table if not exists financial_docs (
  id        bigint generated always as identity primary key,
  content   text not null,
  embedding vector(3072) not null,
  metadata  jsonb
);

-- Create search function
create or replace function match_financial_docs(
    query_embedding vector,
    match_threshold double precision,
    match_count integer
) returns table (
    id bigint, content text, metadata jsonb, similarity double precision
) language sql stable as $$
  select id, content, metadata,
         1 - (embedding <=> query_embedding) as similarity
  from financial_docs
  where 1 - (embedding <=> query_embedding) >= match_threshold
  order by similarity desc
  limit match_count;
$$;
```

### 3. Run

```bash
go run cmd/server/main.go
```

Open [http://localhost:8080](http://localhost:8080) in your browser.

### 4. Docker (Optional)

```bash
docker compose up --build
```

## 📡 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/health` | Health check |
| `GET` | `/` | Web UI |
| `POST` | `/api/chat` | AI chat with function calling |
| `POST` | `/api/search` | Semantic document search |
| `POST` | `/api/upload` | Upload PDF to knowledge base |

### Example: Chat

```bash
curl -X POST http://localhost:8080/api/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "Analyze AAPL stock"}'
```

### Example: Search

```bash
curl -X POST http://localhost:8080/api/search \
  -H "Content-Type: application/json" \
  -d '{"query": "revenue growth", "threshold": 0.5, "count": 5}'
```

### Example: Upload PDF

```bash
curl -X POST http://localhost:8080/api/upload \
  -F "file=@annual-report.pdf"
```

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Build check
go build ./...
```

A [Bruno](https://www.usebruno.com/) collection is included in `bruno/` for manual API testing.

## 🛠️ Tech Stack

| Component | Technology | Purpose |
|-----------|------------|---------|
| Backend | Go + Echo | HTTP server, routing, middleware |
| Chat LLM | Groq (Llama 3.3) | Natural language understanding & generation |
| Embeddings | Google Gemini | Vector embedding generation |
| Vector DB | Supabase pgvector | Document storage & semantic search |
| Stock Data | Alpha Vantage | Real-time market data |
| Frontend | HTML/CSS/JS | User interface |
| Deploy | Docker Compose | Containerization |

## 📝 License

MIT License — see [LICENSE](LICENSE) for details.
