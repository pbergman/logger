package logger

import (
	"bytes"
	"context"
	"testing"
)

func TestLogger_ChannelsAndContextOverride(t *testing.T) {
	var buf = new(bytes.Buffer)
	var writer = NewWriterHandler(
		nil,
		buf,
		NewLineFormatter("{{ .Channel }}.{{ .Level }}:{{ .Message }};"),
	)

	var root = New("app", writer)
	var db = root.WithSubChannel("db")
	var auth = db.WithChannel("auth")

	root.Info("boot")
	db.Warn("slow query")
	auth.Info("login")
	root.InfoContext(WithSubChannel(context.Background(), "worker"), "job")

	expected := "app.INFO:boot;app.db.WARN:slow query;auth.INFO:login;worker.INFO:job;"
	if buf.String() != expected {
		t.Fatalf("expected %q, got %q", expected, buf.String())
	}
}
