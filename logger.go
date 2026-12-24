package logger

import (
	"log/slog"
)

func New(channel string, handler slog.Handler) *slog.Logger {

	if x, ok := handler.(*ChannelHandler); ok {
		switch {
		case x.channel == "":
			// Keep channel as-is
		case channel == "":
			channel = x.channel
		default:
			channel = x.channel + "." + channel
		}
		handler = x.inner
	}
	return slog.New(&ChannelHandler{channel: channel, inner: handler})
}
