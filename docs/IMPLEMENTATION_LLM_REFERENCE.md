# Implementation Doc (LLM Reference)

## Architecture Flow
1. Client sends URL or text to `POST /submit`.
2. API validates input and computes content hash.
3. If hash exists in Redis, API creates completed cached job and returns `job_id`.
4. If not cached, API creates queued job in PostgreSQL and pushes job to worker queue.
5. Worker updates status to processing.
6. Worker fetches URL content (if source is URL).
7. Worker sends content to LLM summarizer.
8. Worker stores summary in PostgreSQL and caches summary in Redis.
9. Client polls `GET /status/:id` and fetches output from `GET /result/:id`.

## LLM Integration Reference
- File: `service/llm_client.go`
- Provider endpoint: `https://api.openai.com/v1/chat/completions`
- Model source: `OPENAI_MODEL`
- Auth header: `Authorization: Bearer <OPENAI_API_KEY>`
- Timeout: `LLM_TIMEOUT_SECONDS`
- Fallback: if `OPENAI_API_KEY` is empty, local fallback summary is returned.

## Endpoint Purpose Map
- `POST /submit`: Create async summary job from URL or text.
- `GET /status/:id`: Read current state of job (`queued`, `processing`, `completed`, `failed`).
- `GET /result/:id`: Read final summary for completed job.

## API Contracts

### 1) POST /submit
Purpose: Submit content for async summarization.

Headers:
- `Content-Type: application/json`
- `Accept: application/json`

Path Params:
- None

Query Params:
- None

Request Body (choose one only):
```json
{
  "url": "https://example.com/article"
}
```
```json
{
  "text": "Long content to summarize..."
}
```

Success Response: `202 Accepted`
```json
{
  "job_id": "abc123",
  "status": "queued"
}
```

Validation Error Response: `400 Bad Request`
```json
{
  "error": "either url or text is required"
}
```

### 2) GET /status/:id
Purpose: Check job status.

Headers:
- `Accept: application/json`

Path Params:
- `id` (string, required): Job ID

Query Params:
- None

Request Body:
- None

Success Response: `200 OK`
```json
{
  "job_id": "abc123",
  "status": "completed",
  "created_at": "2024-01-15T10:00:00Z"
}
```

Not Found Response: `404 Not Found`
```json
{
  "error": "job not found"
}
```

### 3) GET /result/:id
Purpose: Retrieve summary result.

Headers:
- `Accept: application/json`

Path Params:
- `id` (string, required): Job ID

Query Params:
- None

Request Body:
- None

Success Response: `200 OK`
```json
{
  "job_id": "abc123",
  "original_url": "https://example.com/article",
  "summary": "This article discusses...",
  "cached": false,
  "processing_time_ms": 2340
}
```

Not Completed Response: `409 Conflict`
```json
{
  "error": "job is not completed"
}
```

Failed Job Response: `422 Unprocessable Entity`
```json
{
  "error": "job failed: <failure_reason>"
}
```

## Failure Handling
- Invalid URL or invalid input shape: reject on submit.
- URL fetch failure: mark job as failed.
- LLM timeout or provider error: mark job as failed.
- Queue backpressure (full queue): mark job as failed.
