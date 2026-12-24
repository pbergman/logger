package logger

import (
	"context"
	"log/slog"
	"time"
)

func NewLogRecord(ctx context.Context, record *slog.Record, aggregator AttrAggregator) FormatContext {

	var channel, _ = ChannelFromContext(ctx)

	return &LogRecord{
		channel:    channel,
		record:     record,
		aggregator: aggregator,
	}
}

type LogRecord struct {
	record     *slog.Record
	channel    string
	aggregator AttrAggregator
	attrs      []slog.Attr
	resolved   bool
}

func (x *LogRecord) Channel() string {
	return x.channel
}

func (x *LogRecord) Message() string {
	return x.record.Message
}

func (x *LogRecord) Level() slog.Level {
	return x.record.Level
}

func (x *LogRecord) Attr() []slog.Attr {
	if false == x.resolved {
		x.resolved = true

		if nil == x.aggregator {
			if n := x.record.NumAttrs(); n > 0 {
				x.attrs = make([]slog.Attr, 0, n)
				x.record.Attrs(func(attr slog.Attr) bool {
					x.attrs = append(x.attrs, attr)
					return true
				})
			}
		} else {
			x.attrs = x.aggregator(x.record)
		}
	}

	return x.attrs
}

func (x *LogRecord) Time() time.Time {
	return x.record.Time
}
