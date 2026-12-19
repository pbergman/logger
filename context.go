package logger

import (
	"context"
)

type ctxKey string

const ctxLoggerChannel ctxKey = "logger.channel"

func WithChannel(ctx context.Context, name string) context.Context {

	if ctx == nil {
		ctx = context.Background()
	}

	return context.WithValue(ctx, ctxLoggerChannel, name)
}

func WithSubChannel(ctx context.Context, sub string) context.Context {

	if sub == "" {
		return ctx
	}

	if current, ok := ChannelFromContext(ctx); ok {
		return WithChannel(ctx, current+"."+sub)
	}

	return WithChannel(ctx, sub)
}

func ChannelFromContext(ctx context.Context) (string, bool) {

	if ctx == nil {
		return "", false
	}

	name, ok := ctx.Value(ctxLoggerChannel).(string)

	return name, ok && name != ""
}
