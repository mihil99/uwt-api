package domain

import "context"

type contextKey string

const contextUserIDKey contextKey = "user_id"

// ContextWithUserID returns a context carrying the authenticated user ID.
func ContextWithUserID(ctx context.Context, userId uint64) context.Context {
	return context.WithValue(ctx, contextUserIDKey, userId)
}

// UserIDFromContext extracts the authenticated user ID from context.
func UserIDFromContext(ctx context.Context) (uint64, bool) {
	value := ctx.Value(contextUserIDKey)
	userId, ok := value.(uint64)
	return userId, ok
}
