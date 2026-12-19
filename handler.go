package logger

import (
	"context"
	"log/slog"
	"slices"
)

type AttributeEditor interface {
	Handle([]slog.Attr) []slog.Attr
}

type BaseAttributes []slog.Attr

func (g BaseAttributes) Handle(attrs []slog.Attr) []slog.Attr {
	return append(slices.Clone(g), attrs...)
}

type GroupAttribute string

func (g GroupAttribute) Handle(attrs []slog.Attr) []slog.Attr {
	if len(attrs) == 0 {
		return nil
	}

	return []slog.Attr{
		slog.GroupAttrs(string(g), attrs...),
	}
}

type handler struct {
	opts      *slog.HandlerOptions
	modifiers []AttributeEditor
}

func (h *handler) Enabled(ctx context.Context, level slog.Level) bool {
	var threshold = slog.LevelInfo

	if nil != h.opts && h.opts.Level != nil {
		threshold = h.opts.Level.Level()
	}

	return level >= threshold
}

func (h *handler) withAttributeEditor(editor AttributeEditor) []AttributeEditor {
	editors := slices.Clone(h.modifiers)
	return append(editors, editor)
}

func (h *handler) WithGroup(name string) handler {
	if name == "" {
		return *h
	}

	return handler{
		opts:      h.opts,
		modifiers: h.withAttributeEditor(GroupAttribute(name)),
	}
}

func (h *handler) WithAttrs(attrs []slog.Attr) handler {
	if len(attrs) == 0 {
		return *h
	}

	return handler{
		opts:      h.opts,
		modifiers: h.withAttributeEditor(BaseAttributes(attrs)),
	}
}

func (h *handler) getAttributes(record *slog.Record) []slog.Attr {
	var attrs = slices.Collect(AttrIterator(record))

	for i := len(h.modifiers) - 1; i >= 0; i-- {
		attrs = h.modifiers[i].Handle(attrs)
	}

	if h.opts != nil && h.opts.AddSource {
		if src := record.Source(); src != nil {
			attrs = slices.Insert(attrs, 0, slog.Any(slog.SourceKey, src))
		}
	}

	if h.opts != nil && h.opts.ReplaceAttr != nil {
		var list = make([]slog.Attr, 0, len(attrs))

		for _, attr := range attrs {
			if x := h.filterAttribute(nil, attr); false == x.Equal(EmptyAttr) {
				list = append(list, x)
			}
		}

		attrs = list
	}

	return attrs
}

func (h *handler) filterAttribute(groups []string, attr slog.Attr) slog.Attr {
	if h.opts.ReplaceAttr != nil {
		attr = h.opts.ReplaceAttr(groups, attr)
	}

	if attr.Equal(EmptyAttr) {
		return EmptyAttr
	}

	var value = attr.Value

	if value.Kind() == slog.KindLogValuer {
		value = value.LogValuer().LogValue()
	}

	if value.Kind() == slog.KindGroup {
		var (
			items      = value.Group()
			attrs      = make([]slog.Attr, 0, len(items))
			nextGroups = append(slices.Clone(groups), attr.Key)
		)

		for _, item := range items {
			if x := h.filterAttribute(nextGroups, item); false == x.Equal(EmptyAttr) {
				attrs = append(attrs, x)
			}
		}

		if len(attrs) == 0 {
			return EmptyAttr
		}

		return slog.GroupAttrs(attr.Key, attrs...)
	}

	return attr
}
