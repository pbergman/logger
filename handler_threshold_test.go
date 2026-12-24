package logger

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"
)

func TestThresholdHandler_BuffersUntilThresholdAndEvictsOldest(t *testing.T) {
	var buf = new(bytes.Buffer)
	var writer = NewWriterHandler(
		&slog.HandlerOptions{Level: slog.LevelDebug},
		buf,
		NewLineFormatter("{{ if .Channel }}{{ .Channel }}.{{ end }}{{ .Level }}:{{ .Message }};"),
	)

	// Buffer up to 2 records; flush when Error or higher arrives.
	var threshold = NewThresholdHandler(
		&slog.HandlerOptions{Level: slog.LevelError},
		2,
		writer,
	)

	var log = New("app", threshold)

	log.Debug("msg-1") // queued [msg-1]
	log.Info("msg-2")  // queued [msg-1, msg-2]
	log.Warn("msg-3")  // evicts msg-1 -> queued [msg-2, msg-3]

	if buf.Len() != 0 {
		t.Fatalf("expected buffer to be empty before threshold, got: %s", buf.String())
	}

	// Trigger flush (evicts msg-2 -> queued [msg-3, msg-4], then drains)
	log.Error("msg-4")

	if buf.String() != "app.WARN:msg-3;app.ERROR:msg-4;" {
		t.Fatalf("unexpected flushed output: %s", buf.String())
	}

	buf.Reset()

	// Ensure queue reset after flush and still buffers subsequent sub-threshold logs
	log.Info("msg-5")
	if buf.Len() != 0 {
		t.Fatalf("expected buffer to stay empty after reset, got: %s", buf.String())
	}
}

func TestThresholdHandler_PreservesChannelAndAttrsPerRecord(t *testing.T) {
	var buf = new(bytes.Buffer)
	var writer = NewWriterHandler(
		&slog.HandlerOptions{Level: slog.LevelDebug},
		buf,
		NewLineFormatter("{{ .Channel }}.{{ .Level }}:{{ .Message }} {{ attr_text_print .Attr }};"),
	)

	var threshold = NewThresholdHandler(
		&slog.HandlerOptions{Level: slog.LevelError},
		5,
		writer,
	)

	var root = New("app", threshold)
	var db = New("db", root.Handler()).With("driver", "postgres")
	var http = New("http", root.Handler()).With("method", "POST")

	db.Debug("query started")
	http.Error("request failed")

	expected := "app.db.DEBUG:query started [driver=postgres];app.http.ERROR:request failed [method=POST];"
	if buf.String() != expected {
		t.Fatalf("expected %q, got %q", expected, buf.String())
	}
}

type failingHandler struct {
	err error
}

func (f failingHandler) Enabled(context.Context, slog.Level) bool  { return true }
func (f failingHandler) Handle(context.Context, slog.Record) error { return f.err }
func (f failingHandler) WithAttrs([]slog.Attr) slog.Handler        { return f }
func (f failingHandler) WithGroup(string) slog.Handler             { return f }

func TestThresholdHandler_ReturnsJoinedErrorsOnFlush(t *testing.T) {
	boom := errors.New("write failed")
	h := NewThresholdHandler(
		&slog.HandlerOptions{Level: slog.LevelError},
		3,
		failingHandler{err: boom},
	)

	log := slog.New(h)
	log.Debug("buffered-1")
	log.Debug("buffered-2")

	err := h.Handle(context.Background(), slog.NewRecord(time.Time{}, slog.LevelError, "trigger", 0))
	if false == errors.Is(err, boom) {
		t.Fatalf("expected joined error wrapping %v, got %v", boom, err)
	}
}
