package logger

import (
	"bytes"
	"testing"
)

func TestNew_ChannelsAndSubChannels(t *testing.T) {
	var buf = new(bytes.Buffer)
	var writer = NewWriterHandler(
		nil,
		buf,
		NewLineFormatter("{{ if .Channel }}{{ .Channel }}.{{ end }}{{ .Level }}:{{ .Message }};"),
	)

	var root = New("app", writer)
	var db = New("db", root.Handler())
	var emptyParent = New("worker", NewChannelHandler("", writer))

	root.Info("boot")
	db.Warn("slow query")
	emptyParent.Info("job")

	expected := "app.INFO:boot;app.db.WARN:slow query;worker.INFO:job;"
	if buf.String() != expected {
		t.Fatalf("expected %q, got %q", expected, buf.String())
	}
}
