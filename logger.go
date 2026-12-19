package logger

import (
	"log/slog"
)

type Logger struct {
	*slog.Logger
	channel string
}

func New(channel string, h slog.Handler) *Logger {
	if channel != "" {
		if ch, ok := h.(ChannelAwareHandler); ok {
			h = ch.WithChannel(channel)
		} else {
			h = NewChannelHandler(channel, h)
		}
	}

	return &Logger{
		Logger:  slog.New(h),
		channel: channel,
	}
}

func (l *Logger) Channel() string {
	return l.channel
}

func (l *Logger) WithChannel(channel string) *Logger {
	h := l.Handler()

	if ch, ok := h.(ChannelAwareHandler); ok {
		h = ch.WithChannel(channel)
	} else {
		h = NewChannelHandler(channel, h)
	}

	return &Logger{
		Logger:  slog.New(h),
		channel: channel,
	}
}

func (l *Logger) WithSubChannel(sub string) *Logger {
	if sub == "" {
		return l
	}

	if l.channel != "" {
		return l.WithChannel(l.channel + "." + sub)
	}

	return l.WithChannel(sub)
}

func (l *Logger) With(args ...any) *Logger {
	if len(args) == 0 {
		return l
	}

	return &Logger{
		Logger:  l.Logger.With(args...),
		channel: l.channel,
	}
}

func (l *Logger) WithGroup(name string) *Logger {
	if name == "" {
		return l
	}

	return &Logger{
		Logger:  l.Logger.WithGroup(name),
		channel: l.channel,
	}
}

func (l *Logger) Close() error {
	if closer, ok := l.Handler().(interface{ Close() error }); ok {
		return closer.Close()
	}

	return nil
}
