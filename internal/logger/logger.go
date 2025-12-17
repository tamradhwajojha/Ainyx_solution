package logger

import (
	"go.uber.org/zap"
)

// New creates a new zap.Logger configured for the given environment.
func New(env string) *zap.Logger {
	if env == "production" {
		l, _ := zap.NewProduction()
		return l
	}
	l, _ := zap.NewDevelopment()
	return l
}

// Field is an alias to zap.Field so callers don't have to import zap directly.
type Field = zap.Field

// Error is a convenience helper for logging an error field.
func Error(key string, err error) Field {
	return zap.Error(err)
}





