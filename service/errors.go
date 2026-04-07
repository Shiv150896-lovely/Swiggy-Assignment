package service

import "errors"

var (
	ErrJobNotFound     = errors.New("job not found")
	ErrJobNotCompleted = errors.New("job is not completed")
	ErrJobFailed       = errors.New("job failed")
	ErrQueueFull       = errors.New("job queue is full")
)
