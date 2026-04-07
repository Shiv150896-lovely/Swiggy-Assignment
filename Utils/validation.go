package utils

import (
	"errors"
	"net/url"
	"strings"
)

var (
	ErrURLOrTextRequired = errors.New("either url or text is required")
	ErrOnlyOneInput      = errors.New("provide only one input: url or text")
	ErrInvalidURL        = errors.New("invalid url")
)

func ValidateSubmitInput(rawURL, rawText string) (string, string, error) {
	trimmedURL := strings.TrimSpace(rawURL)
	trimmedText := strings.TrimSpace(rawText)

	hasURL := trimmedURL != ""
	hasText := trimmedText != ""

	if !hasURL && !hasText {
		return "", "", ErrURLOrTextRequired
	}
	if hasURL && hasText {
		return "", "", ErrOnlyOneInput
	}

	if hasURL {
		if !isValidURL(trimmedURL) {
			return "", "", ErrInvalidURL
		}
		return "url", trimmedURL, nil
	}

	return "text", trimmedText, nil
}

func isValidURL(raw string) bool {
	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https"
}
