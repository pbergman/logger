package logger

import (
	"context"
	"log/slog"
)

func NewChannelHandler(channel string, inner slog.Handler) slog.Handler {
	return &ChannelHandler{
		channel: channel,
		inner:   inner,
	}
}

type ChannelHandler struct {
	channel string
	inner   slog.Handler
}

func (h *ChannelHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h *ChannelHandler) Handle(ctx context.Context, r slog.Record) error {
	return h.inner.Handle(WithChannel(ctx, h.channel), r)
}

func (h *ChannelHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &ChannelHandler{
		channel: h.channel,
		inner:   h.inner.WithAttrs(attrs),
	}
}

func (h *ChannelHandler) WithGroup(name string) slog.Handler {
	return &ChannelHandler{
		channel: h.channel,
		inner:   h.inner.WithGroup(name),
	}
}

func (h *ChannelHandler) Close() error {
	if closer, ok := h.inner.(interface{ Close() error }); ok {
		return closer.Close()
	}

	return nil
}

var (
	_ slog.Handler = (*ChannelHandler)(nil)
)
