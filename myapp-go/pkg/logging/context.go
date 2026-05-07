package logging

import (
	"context"
	"log/slog"
)

// nopLogger is a "no operation" logger that discards all log messages.
var nopLogger = slog.New(slog.DiscardHandler)

// loggerCtxKey is the context key where logger is stored.
type loggerCtxKey struct{}

// ContextWithLogger returns a new context enriched with logger.
func ContextWithLogger(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerCtxKey{}, logger)
}

// LoggerFromContext returns the logger stored in the context,
// or a "no operation" logger if none is present in the context.
func LoggerFromContext(ctx context.Context) *slog.Logger {
	if logger, found := ctx.Value(loggerCtxKey{}).(*slog.Logger); found {
		return logger
	}

	return nopLogger
}
