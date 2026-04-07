# Async Content Summarizer (Gin + PostgreSQL + Redis)

## Setup
1. Install Go 1.22+
2. Install and run PostgreSQL
3. Install and run Redis
4. Copy `.env.example` to `.env` and update values
5. Run:

```bash
go mod tidy
go run .
```

Server starts on `APP_PORT` (default `8080`).

## API Endpoints
- `POST /submit`
- `GET /status/:id`
- `GET /result/:id`

## Docs
- Plan: `docs/PLAN.md`
- Implementation + LLM Reference: `docs/IMPLEMENTATION_LLM_REFERENCE.md`
