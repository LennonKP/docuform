package ctxkey

import (
	"context"

	"github.com/google/uuid"
)

type contextKey string

const (
	UserIDKey contextKey = "user_id"
	EmailKey  contextKey = "email"
	NameKey   contextKey = "name"
)

// SetUserID stores the user ID in the context
func SetUserID(ctx context.Context, userId uuid.UUID) context.Context {
	return context.WithValue(ctx, UserIDKey, userId)
}

// SetEmail stores the email in the context
func SetEmail(ctx context.Context, email string) context.Context {
	return context.WithValue(ctx, EmailKey, email)
}

// SetName stores the name in the context
func SetName(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, NameKey, name)
}

// GetUserID retrieves the user ID from the context
func GetUserID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(UserIDKey).(uuid.UUID)
	return id, ok
}

// GetEmail retrieves the email from the context
func GetEmail(ctx context.Context) (string, bool) {
	email, ok := ctx.Value(EmailKey).(string)
	return email, ok
}

// GetName retrieves the name from the context
func GetName(ctx context.Context) (string, bool) {
	name, ok := ctx.Value(NameKey).(string)
	return name, ok
}
