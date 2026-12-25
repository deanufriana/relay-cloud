// Package logger provides the process-wide slog setup (PRD §3, §11.3).
package logger

import (
	"context"
	"log/slog"
	"os"
	"strings"
)

type ctxKey struct{}

// New builds the root logger. JSON in production, human-readable text otherwise.
func New(level, format string) *slog.Logger {
	opts := &slog.HandlerOptions{Level: parseLevel(level)}

	var h slog.Handler
	if strings.EqualFold(format, "text") {
		h = slog.NewTextHandler(os.Stdout, opts)
	} else {
		h = slog.NewJSONHandler(os.Stdout, opts)
	}
	return slog.New(h)
}

func parseLevel(s string) slog.Level {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// With appends request-scoped values that every downstream log line should carry
// (§11.3: requestId, userId, storeId, deviceId).
func With(ctx context.Context, args ...any) context.Context {
	if len(args) == 0 {
		return ctx
	}
	prev, _ := ctx.Value(ctxKey{}).([]any)
	merged := make([]any, len(prev)+len(args))
	copy(merged, prev)
	copy(merged[len(prev):], args)
	return context.WithValue(ctx, ctxKey{}, merged)
}

// From returns the request-scoped logger, falling back to the default logger.
func From(ctx context.Context) *slog.Logger {
	if args, ok := ctx.Value(ctxKey{}).([]any); ok && len(args) > 0 {
		return slog.Default().With(args...)
	}
	return slog.Default()
}

// SetDefault installs l as the process logger.
func SetDefault(l *slog.Logger) { slog.SetDefault(l) }
