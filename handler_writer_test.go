package logger

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
)

func TestWriterHandler_ChannelFromContext(t *testing.T) {
	var buf = new(bytes.Buffer)
	var h = NewWriterHandler(
		nil,
		buf,
		NewLineFormatter("{{ if .Channel }}{{ .Channel }}.{{ end }}{{ .Level }}:{{ .Message }}"),
	)

	var log = slog.New(h)

	log.Info("no channel")
	if buf.String() != "INFO:no channel" {
		t.Fatalf("unexpected output without channel: %s", buf.String())
	}

	buf.Reset()

	ctx := WithChannel(context.Background(), "app")
	log.InfoContext(ctx, "with channel")
	if buf.String() != "app.INFO:with channel" {
		t.Fatalf("unexpected output with channel: %s", buf.String())
	}

	buf.Reset()

	subCtx := WithSubChannel(ctx, "db")
	log.WarnContext(subCtx, "with subchannel")
	if buf.String() != "app.db.WARN:with subchannel" {
		t.Fatalf("unexpected output with subchannel: %s", buf.String())
	}
}

func TestWriterHandler_SetFormatter(t *testing.T) {
	var buf = new(bytes.Buffer)
	var initial = NewLineFormatter("{{ .Level }}:{{ .Message }}")
	var h = NewWriterHandler(nil, buf, initial)

	if h.GetFormatter() != initial {
		t.Fatal("expected GetFormatter to return initial formatter")
	}

	var log = slog.New(h)
	log.Info("first")

	if buf.String() != "INFO:first" {
		t.Fatalf("unexpected initial output: %s", buf.String())
	}

	buf.Reset()

	var updated = NewLineFormatter("[{{ .Level }}] {{ .Message }}")
	h.SetFormatter(updated)

	if h.GetFormatter() != updated {
		t.Fatal("expected GetFormatter to return updated formatter")
	}

	log.Warn("second")

	if buf.String() != "[WARN] second" {
		t.Fatalf("unexpected updated output: %s", buf.String())
	}
}

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func (s *syncBuffer) Lines() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw := strings.TrimSpace(s.buf.String())
	if raw == "" {
		return nil
	}
	return strings.Split(raw, "\n")
}

func TestWriterHandler_ConcurrentWrites(t *testing.T) {
	var out = new(syncBuffer)
	var h = NewWriterHandler(
		nil,
		out,
		NewLineFormatter("{{ .Channel }}.{{ .Level }} {{ .Message }} {{ attr_text_print .Attr }}\n"),
	)

	var base = New("app", h)

	const goroutines = 10
	const iterations = 20

	var wg sync.WaitGroup
	wg.Add(goroutines + 1)

	for g := range goroutines {
		go func(id int) {
			defer wg.Done()

			sub := New("worker", base.Handler()).With("worker_id", id)
			for i := range iterations {
				sub.Info("tick", "step", i)
			}
		}(g)
	}

	// Concurrently swap formatter to ensure SetFormatter is race-free under load
	go func() {
		defer wg.Done()
		for range iterations {
			h.SetFormatter(NewLineFormatter("{{ .Channel }}.{{ .Level }} {{ .Message }} {{ attr_text_print .Attr }}\n"))
		}
	}()

	wg.Wait()

	lines := out.Lines()
	expectedTotal := goroutines * iterations
	if len(lines) != expectedTotal {
		t.Fatalf("expected %d lines, got %d", expectedTotal, len(lines))
	}

	for _, line := range lines {
		if false == strings.HasPrefix(line, "app.worker.INFO tick [worker_id=") {
			t.Fatalf("corrupted or interleaved line detected: %q", line)
		}
	}
}
