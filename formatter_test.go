package logger

import (
	"bytes"
	"log/slog"
	"testing"
	"time"
)

func TestLineFormatter_AttrLookupAndFormat(t *testing.T) {
	inner := slog.NewRecord(time.Time{}, slog.LevelInfo, "request finished", 0)
	inner.Add(
		slog.Group("http",
			slog.String("method", "GET"),
			slog.Int("status", 200),
		),
		slog.String("ignored", "secret"),
	)

	record := NewLogRecord("api", &inner, nil)

	buf := new(bytes.Buffer)
	tmpl := "{{ .Channel }}.{{ .Level }} {{ .Message }} ({{ attr_lookup .Attr \"http.status\" | attr_format }})"
	fmt := NewLineFormatter(tmpl)

	if err := fmt.Write(buf, record); err != nil {
		t.Fatal(err)
	}

	if buf.String() != "api.INFO request finished (status=200)" {
		t.Fatalf("invalid log output: %s", buf.String())
	}
}
