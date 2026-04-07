# Architecture Overview, Code Walkthrough, Demo, and Edge Cases

## 1. Architecture Overview (Quick Diagram + Explanation)
![alt text](image.png)

Quick explanation:
- The API accepts URL or text input.
- Service layer first checks Redis by content hash.
- On cache hit: job is saved as completed immediately.
- On cache miss: job is queued and processed asynchronously by workers.
- Worker fetches URL content (if needed), calls LLM, stores result in Postgres, and caches summary in Redis.
- Client polls status and then fetches result.

---

## 2. Code Walkthrough (Key Files Only)

1. main.go
- Loads config and initializes PostgreSQL + Redis clients.
- Ensures jobs schema exists.
- Creates LLM client and summarizer service.
- Starts worker pool.
- Registers routes and starts Gin server.

2. routes/routes.go
- Registers middleware: recovery, CORS, request id.
- Registers endpoints:
  - POST /submit
  - GET /status/:id
  - GET /result/:id

3. handler/summary_handler.go
- HTTP layer only.
- Binds request body/params.
- Delegates logic to service.
- Maps service errors to HTTP status codes.

4. service/summarizer_service.go
- Core async orchestration.
- Submit flow: validate -> hash -> redis check -> queue or instant completed.
- Worker flow: processing status -> fetch content -> llm summarize -> update db -> cache redis.
- Status/result retrieval logic.

5. Repository/job_repository.go
- Data access for jobs table.
- Creates and updates job lifecycle states.
- Reads job by id.

Optional supporting files:
- middleware/cors.go: allows frontend origin and handles OPTIONS preflight.
- Utils/validation.go: URL/text validation rules.
- service/content_fetcher.go: URL content extraction.
- service/llm_client.go: LLM integration.

---

## 3. Live Demo: submit -> poll -> get result

### Step A: Submit text
PowerShell:

```powershell
$base='http://localhost:8080'
$body = @{ text='Swiggy async summarizer demo input text for live walkthrough.' } | ConvertTo-Json
$submit = Invoke-RestMethod -Method Post -Uri "$base/submit" -ContentType 'application/json' -Body $body
$submit
```

Expected:
- Returns job_id
- Status is usually queued (or completed on cache hit)

### Step B: Poll status

```powershell
$jobId = $submit.job_id
Invoke-RestMethod -Method Get -Uri "$base/status/$jobId"
```

Expected:
- Status transitions: queued -> processing -> completed (or failed)

### Step C: Get result

```powershell
Invoke-RestMethod -Method Get -Uri "$base/result/$jobId"
```

Expected (completed):
- summary
- cached (true/false)
- processing_time_ms

---

## 4. Edge Cases Handled (Based on Current Code)

1. Invalid request body
- Example: malformed JSON
- Response: 400
- Source: handler layer input binding

2. Invalid URL or invalid input shape
- Example: bad URL, both url and text, or neither provided
- Response: 400
- Source: Utils/validation.go + submit service path

3. Queue full
- If internal queue is full, job is marked failed and submit returns error.
- Response from submit: 400 with queue error

4. Job not found
- Status/Result for unknown id
- Response: 404

5. Result requested before completion
- Response: 409 (job is not completed)

6. Worker failure path
- URL fetch error or LLM error marks job failed.
- Result endpoint returns 422 with failure message.

7. Cache hit optimization
- Same content hash in Redis returns immediate completed job.
- Result shows cached=true.

8. Frontend CORS
- OPTIONS preflight handled.
- Allowed origins include localhost:5173 and 127.0.0.1:5173.

---

## 5. Suggested 5-7 Minute Talk Track

1. 1 minute: architecture diagram and async motivation.
2. 2 minutes: key files walkthrough (main, routes, handler, service, repository).
3. 2 minutes: live demo (submit -> status poll -> result).
4. 1-2 minutes: edge cases (invalid URL, cache hit, failed job).
