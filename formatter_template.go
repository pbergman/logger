package logger

import (
	"io"
	"log/slog"
	"strconv"
	"strings"
	"text/template"
	"time"
	"unicode"
)

const (
	DefaultLineTemplate string = "{{ if not .Time.IsZero }}[{{ .Time.Format \"2006-01-02 15:04:05.000000\" }}] {{ end }}{{ if .Channel }}{{ .Channel }}.{{ end }}{{ printf \"%-6s\" .Level }} {{ .Message }}{{ if .Attr }} {{ attr_text_print .Attr }}{{ end }}\n"
)

type TextTemplateFormatter struct {
	tmpl *template.Template
}

func (t TextTemplateFormatter) Write(writer io.Writer, record FormatContext) error {
	return t.tmpl.Execute(writer, record)
}

func NewTextTemplateFormatter(tmpl *template.Template) Formatter {
	return &TextTemplateFormatter{
		tmpl: tmpl,
	}
}

func shouldQuote(input string) bool {
	if input == "" {
		return true
	}

	for _, x := range input {
		if false == (unicode.IsNumber(x) || unicode.IsLetter(x) || x == '-' || x == '_') {
			return true
		}
	}

	return false
}

func writeAttrText(b *strings.Builder, attribute slog.Attr) {
	resolved := attribute.Value.Resolve()

	// Inline empty-key groups per slog specification
	if attribute.Key == "" && resolved.Kind() == slog.KindGroup {
		for i, item := range resolved.Group() {
			if i > 0 {
				b.WriteByte(',')
			}
			writeAttrText(b, item)
		}
		return
	}

	if attribute.Key != "" {
		if shouldQuote(attribute.Key) {
			b.WriteString(strconv.Quote(attribute.Key))
		} else {
			b.WriteString(attribute.Key)
		}
		b.WriteByte('=')
	}

	switch resolved.Kind() {
	case slog.KindGroup:
		b.WriteByte('[')
		for i, item := range resolved.Group() {
			if i > 0 {
				b.WriteByte(',')
			}
			writeAttrText(b, item)
		}
		b.WriteByte(']')

	case slog.KindInt64:
		b.WriteString(strconv.FormatInt(resolved.Int64(), 10))

	case slog.KindUint64:
		b.WriteString(strconv.FormatUint(resolved.Uint64(), 10))

	case slog.KindFloat64:
		b.WriteString(strconv.FormatFloat(resolved.Float64(), 'g', -1, 64))

	case slog.KindBool:
		b.WriteString(strconv.FormatBool(resolved.Bool()))

	case slog.KindDuration:
		b.WriteString(resolved.Duration().String())

	case slog.KindTime:
		b.WriteString(resolved.Time().Format(time.RFC3339Nano))

	default:
		if resolved.Kind() == slog.KindAny && resolved.Any() == nil {
			b.WriteString("nil")
			return
		}

		str := resolved.String()
		if shouldQuote(str) {
			b.WriteString(strconv.Quote(str))
		} else {
			b.WriteString(str)
		}
	}
}

func attrText(attribute slog.Attr) string {
	var b strings.Builder
	writeAttrText(&b, attribute)
	return b.String()
}

func ParseLineFormatter(line string) (Formatter, error) {
	tmpl := template.New("slog")
	tmpl.Funcs(template.FuncMap{
		"attr_text_print": func(attr []slog.Attr) string {
			var b strings.Builder
			b.WriteByte('[')
			for i, item := range attr {
				if i > 0 {
					b.WriteByte(',')
				}
				writeAttrText(&b, item)
			}
			b.WriteByte(']')
			return b.String()
		},
		"attr_lookup": func(attrs []slog.Attr, path string) slog.Attr {
			return LookupAttr(path, attrs...)
		},
		"attr_format": attrText,
	})

	parsed, err := tmpl.Parse(line)

	if err != nil {
		return nil, err
	}

	return NewTextTemplateFormatter(parsed), nil
}

func NewDefaultLineFormatter() Formatter {
	return NewLineFormatter(DefaultLineTemplate)
}

func NewLineFormatter(line string) Formatter {
	formatter, err := ParseLineFormatter(line)

	if err != nil {
		panic(err)
	}

	return formatter
}
