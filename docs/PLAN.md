# Async Content Summarizer - Plan

## Goal
Build an async summarization backend that accepts URL or text, queues processing, stores results, and supports polling.

## Stack
- Language: Go
- Framework: Gin
- Database: PostgreSQL (pgx)
- Cache: Redis
- Queue: In-process buffered channel with worker pool

## Folder Structure
- config
- database
- handler
- middleware
- service
- models
- Utils
- Repository
- routes
- .env
- main.go
- README.md

## Execution Plan
1. Setup config loading from environment.
2. Setup PostgreSQL and Redis clients.
3. Create jobs table and repository methods.
4. Implement `/submit`, `/status/:id`, `/result/:id` handlers.
5. Add async worker service for URL fetch + LLM summarize.
6. Add Redis caching by normalized content hash.
7. Add failure handling for invalid input, URL fetch errors, and LLM errors.
8. Document setup and API contracts.

## Endpoint Map
- POST /submit: Accept URL or text, create job, enqueue processing, return job_id.
- GET /status/:id: Return job lifecycle status.
- GET /result/:id: Return completed summary payload.
