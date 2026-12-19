package logger

import (
	"context"
	"log/slog"
)

type ChannelAwareHandler interface {
	WithChannel(channel string) slog.Handler
}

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
	if h.channel != "" {
		if _, ok := ChannelFromContext(ctx); false == ok {
			ctx = WithChannel(ctx, h.channel)
		}
	}

	return h.inner.Handle(ctx, r)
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

func (h *ChannelHandler) WithChannel(channel string) slog.Handler {
	return &ChannelHandler{
		channel: channel,
		inner:   h.inner,
	}
}

func (h *ChannelHandler) Close() error {
	if closer, ok := h.inner.(interface{ Close() error }); ok {
		return closer.Close()
	}

	return nil
}

var (
	_ slog.Handler        = (*ChannelHandler)(nil)
	_ ChannelAwareHandler = (*ChannelHandler)(nil)
)
