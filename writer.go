package logger

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
)

// SlogWriter adapts a *slog.Logger to an io.Writer without internal buffering.
// Concurrency safety is delegated entirely to the underlying slog.Handler.
type SlogWriter struct {
	logger *slog.Logger
	level  slog.Level
}

func NewSlogWriter(logger *slog.Logger, level slog.Level) *SlogWriter {

	if logger == nil {
		panic("logger: nil logger")
	}

	return &SlogWriter{
		logger: logger,
		level:  level,
	}
}

func NewDefaultSlogWriter(level slog.Level) *SlogWriter {
	return NewSlogWriter(slog.Default(), level)
}

func (w *SlogWriter) WriteContext(ctx context.Context, p []byte) (int, error) {

	if ctx == nil {
		return 0, errors.New("logger: nil context")
	}

	// Guard before string(msg) to avoid heap
	// allocations when the level is disabled.
	if !w.logger.Enabled(ctx, w.level) {
		return len(p), nil
	}

	w.logger.Log(ctx, w.level, string(bytes.TrimRight(p, "\r\n")))

	return len(p), nil
}

func (w *SlogWriter) Write(p []byte) (int, error) {
	return w.WriteContext(context.Background(), p)
}

var _ io.Writer = (*SlogWriter)(nil)
