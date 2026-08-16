package domain

import "strings"

func IdempotencyScope(clubID, actorID, operation, key string) string {
	parts := []string{clubID, actorID, operation, key}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, ":")
}
