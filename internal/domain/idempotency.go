package domain

import "strings"

func IdempotencyScope(clubID, actorID, operation, key string) string {
	return strings.TrimSpace(key)
}
