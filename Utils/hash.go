package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

func ContentHash(sourceType, content string) string {
	normalized := strings.TrimSpace(strings.ToLower(content))
	raw := sourceType + ":" + normalized
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
