package logger

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
)

type captureHandler struct {
	minLevel slog.Level
	records  []slog.Record
	contexts []context.Context
}

func (h *captureHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.minLevel
}

func (h *captureHandler) Handle(ctx context.Context, r slog.Record) error {
	h.records = append(h.records, r.Clone())
	h.contexts = append(h.contexts, ctx)
	return nil
}

func (h *captureHandler) WithAttrs(_ []slog.Attr) slog.Handler { return h }
func (h *captureHandler) WithGroup(_ string) slog.Handler      { return h }

func TestNewSlogWriter_NilLoggerPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected NewSlogWriter(nil, ...) to panic, but it did not")
		}
	}()

	_ = NewSlogWriter(nil, slog.LevelInfo)
}

func TestNewDefaultSlogWriter(t *testing.T) {
	var buf bytes.Buffer
	orig := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() {
		slog.SetDefault(orig)
	})

	w := NewDefaultSlogWriter(slog.LevelInfo)
	if _, err := w.Write([]byte("default logger works\n")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !bytes.Contains(buf.Bytes(), []byte("default logger works")) {
		t.Errorf("expected output to contain logged message, got %q", buf.String())
	}
}

func TestSlogWriter_Write(t *testing.T) {
	tests := []struct {
		name        string
		writerLevel slog.Level
		minLevel    slog.Level
		input       string
		wantLogged  bool
		wantMsg     string
	}{
		{
			name:        "logs plain message",
			writerLevel: slog.LevelInfo,
			minLevel:    slog.LevelInfo,
			input:       "hello world",
			wantLogged:  true,
			wantMsg:     "hello world",
		},
		{
			name:        "trims trailing LF and returns full input length",
			writerLevel: slog.LevelInfo,
			minLevel:    slog.LevelInfo,
			input:       "hello world\n",
			wantLogged:  true,
			wantMsg:     "hello world",
		},
		{
			name:        "trims trailing CRLF and returns full input length",
			writerLevel: slog.LevelWarn,
			minLevel:    slog.LevelInfo,
			input:       "warning message\r\n",
			wantLogged:  true,
			wantMsg:     "warning message",
		},
		{
			name:        "skips logging when level is disabled",
			writerLevel: slog.LevelDebug,
			minLevel:    slog.LevelInfo,
			input:       "debug details\n",
			wantLogged:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := &captureHandler{minLevel: tt.minLevel}
			w := NewSlogWriter(slog.New(handler), tt.writerLevel)

			n, err := w.Write([]byte(tt.input))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if n != len(tt.input) {
				t.Fatalf("got written byte count %d, want %d", n, len(tt.input))
			}

			if !tt.wantLogged {
				if len(handler.records) != 0 {
					t.Fatalf("expected 0 records, got %d", len(handler.records))
				}
				return
			}

			if len(handler.records) != 1 {
				t.Fatalf("expected 1 record, got %d", len(handler.records))
			}

			got := handler.records[0]
			if got.Message != tt.wantMsg {
				t.Errorf("got message %q, want %q", got.Message, tt.wantMsg)
			}
			if got.Level != tt.writerLevel {
				t.Errorf("got level %v, want %v", got.Level, tt.writerLevel)
			}
		})
	}
}

func TestSlogWriter_WriteContext(t *testing.T) {
	t.Run("returns error on nil context", func(t *testing.T) {
		handler := &captureHandler{minLevel: slog.LevelInfo}
		w := NewSlogWriter(slog.New(handler), slog.LevelInfo)

		n, err := w.WriteContext(nil, []byte("hello"))
		if err == nil {
			t.Fatal("expected error for nil context, got nil")
		}
		if n != 0 {
			t.Errorf("got written byte count %d, want 0", n)
		}
		if len(handler.records) != 0 {
			t.Errorf("expected 0 records, got %d", len(handler.records))
		}
	})

	t.Run("propagates context to handler", func(t *testing.T) {
		type ctxKey string
		const traceKey ctxKey = "trace_id"

		handler := &captureHandler{minLevel: slog.LevelInfo}
		w := NewSlogWriter(slog.New(handler), slog.LevelInfo)

		ctx := context.WithValue(context.Background(), traceKey, "abc-123")
		n, err := w.WriteContext(ctx, []byte("request handled\n"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if n != len("request handled\n") {
			t.Fatalf("got written byte count %d, want %d", n, len("request handled\n"))
		}
		if len(handler.contexts) != 1 {
			t.Fatalf("expected 1 context, got %d", len(handler.contexts))
		}
		if got := handler.contexts[0].Value(traceKey); got != "abc-123" {
			t.Errorf("got context value %v, want %q", got, "abc-123")
		}
	})
}
