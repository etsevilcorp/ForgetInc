package logger

import (
	"context"
	"log/slog"
)

type logkey struct{}

func With(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, logkey{}, logger)
}

func FromContext(ctx context.Context) (*slog.Logger, bool) {
	logger, ok := ctx.Value(logkey{}).(*slog.Logger)
	return logger, ok
}
