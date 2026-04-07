package main

import (
	"context"
	"log"
	"time"

	repository "swiggy-assignment/Repository"
	"swiggy-assignment/config"
	"swiggy-assignment/database"
	"swiggy-assignment/handler"
	"swiggy-assignment/routes"
	"swiggy-assignment/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pgPool, err := database.NewPostgresPool(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("failed to connect postgres: %v", err)
	}
	defer pgPool.Close()

	redisClient, err := database.NewRedisClient(ctx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Fatalf("failed to connect redis: %v", err)
	}
	defer redisClient.Close()

	jobRepo := repository.NewJobRepository(pgPool)
	if err := jobRepo.EnsureSchema(ctx); err != nil {
		log.Fatalf("failed to ensure schema: %v", err)
	}

	llmClient := service.NewLLMClient(cfg.OpenAIAPIKey, cfg.OpenAIModel, time.Duration(cfg.LLMTimeoutSeconds)*time.Second)
	summarizerSvc := service.NewSummarizerService(jobRepo, redisClient, llmClient, 500, time.Duration(cfg.RedisTTLSeconds)*time.Second)
	summarizerSvc.StartWorkers(ctx, cfg.WorkerCount)

	h := handler.NewSummaryHandler(summarizerSvc)
	r := gin.New()
	routes.Register(r, h)

	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
