package logger

import (
	"context"
	"errors"
	"log/slog"
)

type bufferedRecord struct {
	channel string
	record  slog.Record
	handler slog.Handler
}

func NewThresholdHandler(opts *slog.HandlerOptions, size int, inner slog.Handler) slog.Handler {
	return &ThresholdHandler{
		queue: newObjectQueue[bufferedRecord](size),
		inner: inner,
		handler: handler{
			opts: opts,
		},
	}
}

type ThresholdHandler struct {
	handler
	queue *objectQueue[bufferedRecord]
	inner slog.Handler
}

func (h *ThresholdHandler) Enabled(ctx context.Context, level slog.Level) bool {
	if h.handler.Enabled(ctx, level) {
		return true
	}

	return h.inner.Enabled(ctx, level)
}

func (h *ThresholdHandler) WithGroup(name string) slog.Handler {
	return &ThresholdHandler{
		handler: h.handler.WithGroup(name),
		queue:   h.queue,
		inner:   h.inner.WithGroup(name),
	}
}

func (h *ThresholdHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &ThresholdHandler{
		handler: h.handler.WithAttrs(attrs),
		queue:   h.queue,
		inner:   h.inner.WithAttrs(attrs),
	}
}

func (h *ThresholdHandler) Handle(ctx context.Context, r slog.Record) error {
	if false == h.inner.Enabled(ctx, r.Level) && false == h.handler.Enabled(ctx, r.Level) {
		return nil
	}

	channel, _ := ChannelFromContext(ctx)

	h.queue.Push(bufferedRecord{
		channel: channel,
		record:  r.Clone(),
		handler: h.inner,
	})

	if false == h.handler.Enabled(ctx, r.Level) {
		return nil
	}

	var err error

	for _, item := range h.queue.Drain() {

		var flushCtx = ctx

		if item.channel != "" {
			flushCtx = WithChannel(flushCtx, item.channel)
		}

		if x := item.handler.Handle(flushCtx, item.record); x != nil {
			err = errors.Join(err, x)
		}
	}

	return err
}

func (h *ThresholdHandler) Close() error {
	if closer, ok := h.inner.(interface{ Close() error }); ok {
		return closer.Close()
	}

	return nil
}

var _ slog.Handler = (*ThresholdHandler)(nil)
