package logger

import (
	"io"
	"log/slog"
	"time"
)

type FormatContext interface {
	Time() time.Time
	Channel() string
	Message() string
	Level() slog.Level
	Attr() []slog.Attr
}

// Formatter is responsible for formatting log records
type Formatter interface {
	Write(io.Writer, FormatContext) error
}

// FormatAwareHandler is implemented by handlers that separate output
// formatting from the handling of log records by delegating formatting to
// a Formatter.
type FormatAwareHandler interface {
	SetFormatter(formatter Formatter)
	GetFormatter() Formatter
}
