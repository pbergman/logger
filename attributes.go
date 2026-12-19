package logger

import (
	"iter"
	"log/slog"
	"strings"
)

var (
	EmptyAttr slog.Attr
)

type (
	AttrAggregator func(record *slog.Record) []slog.Attr
)

func AttrIterator(record *slog.Record) iter.Seq[slog.Attr] {
	return func(yield func(slog.Attr) bool) {
		record.Attrs(func(attr slog.Attr) bool {
			return yield(attr)
		})
	}
}

func LookupAttr(path string, attrs ...slog.Attr) slog.Attr {
	if path == "" || len(attrs) == 0 {
		return EmptyAttr
	}

	curr, rest, more := strings.Cut(path, ".")

	for _, attr := range attrs {
		value := attr.Value
		if value.Kind() == slog.KindLogValuer {
			value = value.LogValuer().LogValue()
		}

		// Inline unnamed groups expose their children at the current level.
		if attr.Key == "" && value.Kind() == slog.KindGroup {
			if found := LookupAttr(path, value.Group()...); false == found.Equal(EmptyAttr) {
				return found
			}
			continue
		}

		if curr != attr.Key {
			continue
		}

		if false == more {
			return attr
		}

		if value.Kind() == slog.KindGroup {
			if found := LookupAttr(rest, value.Group()...); false == found.Equal(EmptyAttr) {
				return found
			}
		}
	}

	return EmptyAttr
}
