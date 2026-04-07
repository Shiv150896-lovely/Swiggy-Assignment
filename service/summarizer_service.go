package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	repository "swiggy-assignment/Repository"
	utils "swiggy-assignment/Utils"
	"swiggy-assignment/models"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

type SummarizerService struct {
	repo     repository.JobRepository
	redis    *redis.Client
	llm      LLMClient
	queue    chan string
	redisTTL time.Duration
}

func NewSummarizerService(repo repository.JobRepository, redisClient *redis.Client, llm LLMClient, queueSize int, redisTTL time.Duration) *SummarizerService {
	if queueSize <= 0 {
		queueSize = 100
	}
	return &SummarizerService{
		repo:     repo,
		redis:    redisClient,
		llm:      llm,
		queue:    make(chan string, queueSize),
		redisTTL: redisTTL,
	}
}

func (s *SummarizerService) StartWorkers(ctx context.Context, workerCount int) {
	if workerCount <= 0 {
		workerCount = 1
	}
	for i := 0; i < workerCount; i++ {
		go s.worker(ctx)
	}
}

func (s *SummarizerService) Submit(ctx context.Context, req models.SubmitRequest) (models.SubmitResponse, error) {
	sourceType, payload, err := utils.ValidateSubmitInput(req.URL, req.Text)
	if err != nil {
		return models.SubmitResponse{}, err
	}

	contentHash := utils.ContentHash(sourceType, payload)
	cacheKey := s.cacheKey(contentHash)

	cachedSummary, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil && strings.TrimSpace(cachedSummary) != "" {
		job, createErr := s.repo.CreateCompletedJobFromCache(ctx, sourceType, strPtrOrNil(req.URL), strPtrOrNil(req.Text), contentHash, cachedSummary)
		if createErr != nil {
			return models.SubmitResponse{}, createErr
		}
		return models.SubmitResponse{JobID: job.ID, Status: job.Status}, nil
	}
	if err != nil && !errors.Is(err, redis.Nil) {
		return models.SubmitResponse{}, err
	}

	job, err := s.repo.CreateQueuedJob(ctx, sourceType, strPtrOrNil(req.URL), strPtrOrNil(req.Text), contentHash)
	if err != nil {
		return models.SubmitResponse{}, err
	}

	select {
	case s.queue <- job.ID:
	default:
		_ = s.repo.UpdateFailed(ctx, job.ID, ErrQueueFull.Error())
		return models.SubmitResponse{}, ErrQueueFull
	}

	return models.SubmitResponse{JobID: job.ID, Status: job.Status}, nil
}

func (s *SummarizerService) GetStatus(ctx context.Context, id string) (models.StatusResponse, error) {
	job, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.StatusResponse{}, ErrJobNotFound
		}
		return models.StatusResponse{}, err
	}

	return models.StatusResponse{
		JobID:     job.ID,
		Status:    job.Status,
		CreatedAt: job.CreatedAt,
	}, nil
}

func (s *SummarizerService) GetResult(ctx context.Context, id string) (models.ResultResponse, error) {
	job, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.ResultResponse{}, ErrJobNotFound
		}
		return models.ResultResponse{}, err
	}

	if job.Status == models.StatusFailed {
		return models.ResultResponse{}, fmt.Errorf("%w: %s", ErrJobFailed, valueOrDefault(job.ErrorMessage, "processing failed"))
	}
	if job.Status != models.StatusCompleted || job.Summary == nil {
		return models.ResultResponse{}, ErrJobNotCompleted
	}

	processingTime := 0
	if job.ProcessingTimeMS != nil {
		processingTime = *job.ProcessingTimeMS
	}

	return models.ResultResponse{
		JobID:            job.ID,
		OriginalURL:      job.OriginalURL,
		Summary:          *job.Summary,
		Cached:           job.Cached,
		ProcessingTimeMS: processingTime,
	}, nil
}

func (s *SummarizerService) worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case jobID := <-s.queue:
			s.processJob(ctx, jobID)
		}
	}
}

func (s *SummarizerService) processJob(ctx context.Context, jobID string) {
	if err := s.repo.UpdateStatusProcessing(ctx, jobID); err != nil {
		return
	}

	job, err := s.repo.GetByID(ctx, jobID)
	if err != nil {
		return
	}

	started := time.Now()

	var inputText string
	if job.SourceType == "url" {
		if job.OriginalURL == nil {
			_ = s.repo.UpdateFailed(ctx, jobID, "missing original_url")
			return
		}
		inputText, err = fetchURLContent(ctx, *job.OriginalURL)
		if err != nil {
			_ = s.repo.UpdateFailed(ctx, jobID, err.Error())
			return
		}
	} else {
		if job.OriginalText == nil || strings.TrimSpace(*job.OriginalText) == "" {
			_ = s.repo.UpdateFailed(ctx, jobID, "missing original_text")
			return
		}
		inputText = *job.OriginalText
	}

	summary, err := s.llm.Summarize(ctx, inputText)
	if err != nil {
		_ = s.repo.UpdateFailed(ctx, jobID, err.Error())
		return
	}

	processingTime := int(time.Since(started).Milliseconds())
	if err := s.repo.UpdateCompleted(ctx, jobID, summary, processingTime, false); err != nil {
		_ = s.repo.UpdateFailed(ctx, jobID, err.Error())
		return
	}

	if err := s.redis.Set(ctx, s.cacheKey(job.ContentHash), summary, s.redisTTL).Err(); err != nil {
		_ = s.repo.UpdateFailed(ctx, jobID, err.Error())
	}
}

func (s *SummarizerService) cacheKey(hash string) string {
	return "summary:" + hash
}

func strPtrOrNil(s string) *string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func valueOrDefault(value *string, fallback string) string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return fallback
	}
	return *value
}
