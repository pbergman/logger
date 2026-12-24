package logger

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"
)

type nestedValuer struct {
	val slog.Value
}

func (v nestedValuer) LogValue() slog.Value {
	return v.val
}

func TestLineFormatter_Write(t *testing.T) {
	fixedTime := time.Date(2026, 12, 22, 10, 0, 0, 123456000, time.UTC)

	tests := []struct {
		name      string
		formatter Formatter
		channel   string
		time      time.Time
		level     slog.Level
		msg       string
		attrs     []slog.Attr
		want      string
	}{
		{
			name:      "default formatter with timestamp channel and attrs",
			formatter: NewDefaultLineFormatter(),
			channel:   "api",
			time:      fixedTime,
			level:     slog.LevelInfo,
			msg:       "request finished",
			attrs: []slog.Attr{
				slog.String("method", "GET"),
				slog.Int("status", 200),
			},
			want: "[2026-12-22 10:00:00.123456] api.INFO   request finished [method=GET,status=200]\n",
		},
		{
			name:      "default formatter omits zero time and empty channel",
			formatter: NewDefaultLineFormatter(),
			channel:   "",
			time:      time.Time{},
			level:     slog.LevelWarn,
			msg:       "cache miss",
			attrs:     nil,
			want:      "WARN   cache miss\n",
		},
		{
			name:      "attr_lookup and attr_format on nested group",
			formatter: NewLineFormatter("{{ .Channel }}.{{ .Level }} {{ .Message }} ({{ attr_lookup .Attr \"http.status\" | attr_format }})"),
			channel:   "api",
			level:     slog.LevelInfo,
			msg:       "request finished",
			attrs: []slog.Attr{
				slog.Group("http",
					slog.String("method", "GET"),
					slog.Int("status", 200),
				),
				slog.String("ignored", "secret"),
			},
			want: "api.INFO request finished (status=200)",
		},
		{
			name:      "quotes keys and values with spaces or special characters",
			formatter: NewLineFormatter("{{ attr_text_print .Attr }}"),
			level:     slog.LevelInfo,
			attrs: []slog.Attr{
				slog.String("user name", "Jane Doe"),
				slog.String("empty", ""),
				slog.String("safe-key_1", "ok_value-1"),
			},
			want: "[\"user name\"=\"Jane Doe\",empty=\"\",safe-key_1=ok_value-1]",
		},
		{
			name:      "resolves nested LogValuer chains",
			formatter: NewLineFormatter("{{ attr_text_print .Attr }}"),
			level:     slog.LevelInfo,
			attrs: []slog.Attr{
				slog.Any("token", nestedValuer{
					val: slog.AnyValue(nestedValuer{
						val: slog.StringValue("redacted"),
					}),
				}),
			},
			want: "[token=redacted]",
		},
		{
			name:      "inlines empty-key groups",
			formatter: NewLineFormatter("{{ attr_text_print .Attr }}"),
			level:     slog.LevelInfo,
			attrs: []slog.Attr{
				slog.Group("",
					slog.String("a", "1"),
					slog.Int("b", 2),
				),
			},
			want: "[a=1,b=2]",
		},
		{
			name:      "formats time duration bool float and nil cleanly",
			formatter: NewLineFormatter("{{ attr_text_print .Attr }}"),
			level:     slog.LevelInfo,
			attrs: []slog.Attr{
				slog.Time("ts", fixedTime),
				slog.Duration("took", 150*time.Millisecond),
				slog.Bool("ok", true),
				slog.Float64("ratio", 0.75),
				slog.Any("err", nil),
			},
			want: "[ts=2026-12-22T10:00:00.123456Z,took=150ms,ok=true,ratio=0.75,err=nil]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inner := slog.NewRecord(tt.time, tt.level, tt.msg, 0)
			inner.AddAttrs(tt.attrs...)

			var ctx = context.Background()

			if tt.channel != "" {
				ctx = WithChannel(ctx, tt.channel)
			}

			record := NewLogRecord(ctx, &inner, nil)
			var buf bytes.Buffer
			if err := tt.formatter.Write(&buf, record); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got := buf.String(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseLineFormatter_InvalidTemplate(t *testing.T) {
	if _, err := ParseLineFormatter("{{ .Unclosed"); err == nil {
		t.Fatal("expected error for invalid template syntax, got nil")
	}
}

func TestNewLineFormatter_PanicsOnInvalidTemplate(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected NewLineFormatter to panic on invalid template, but it did not")
		}
	}()

	_ = NewLineFormatter("{{ .Unclosed")
}
