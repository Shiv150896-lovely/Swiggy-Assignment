package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type LLMClient interface {
	Summarize(ctx context.Context, content string) (string, error)
}

type openAIClient struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewLLMClient(apiKey, model string, timeout time.Duration) LLMClient {
	return &openAIClient{
		apiKey: apiKey,
		model:  model,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *openAIClient) Summarize(ctx context.Context, content string) (string, error) {
	if strings.TrimSpace(c.apiKey) == "" {
		return fallbackSummary(content), nil
	}

	payload := map[string]any{
		"model": c.model,
		"messages": []map[string]string{
			{
				"role":    "system",
				"content": "You are a concise summarization assistant. Return a short factual summary in 3-5 sentences.",
			},
			{
				"role":    "user",
				"content": content,
			},
		},
		"temperature": 0.2,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.openai.com/v1/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("llm request failed with status %d", resp.StatusCode)
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", err
	}

	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("empty llm response")
	}

	summary := strings.TrimSpace(parsed.Choices[0].Message.Content)
	if summary == "" {
		return "", fmt.Errorf("empty summary from llm")
	}
	return summary, nil
}

func fallbackSummary(content string) string {
	text := strings.TrimSpace(content)
	if text == "" {
		return "No content available to summarize."
	}

	max := 500
	if len(text) > max {
		text = text[:max]
	}

	return "Summary (fallback): " + text
}
