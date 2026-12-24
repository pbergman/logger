package logger

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
)

func NewWriterHandler(opts *slog.HandlerOptions, writer io.Writer, formatter Formatter) *WriterHandler {
	return &WriterHandler{
		writer:    writer,
		formatter: formatter,
		mutex:     new(sync.RWMutex),
		pool:      newBufferPool(),
		handler: handler{
			opts: opts,
		},
	}
}

type WriterHandler struct {
	handler
	writer    io.Writer
	mutex     *sync.RWMutex
	pool      *bufferPool
	formatter Formatter
}

func (w *WriterHandler) SetFormatter(formatter Formatter) {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	w.formatter = formatter
}

func (w *WriterHandler) GetFormatter() Formatter {
	w.mutex.RLock()
	defer w.mutex.RUnlock()

	return w.formatter
}

func (w *WriterHandler) Close() error {
	if v, ok := w.writer.(io.Closer); ok {
		return v.Close()
	}

	return nil
}

func (w *WriterHandler) withHandler(h handler) slog.Handler {
	return &WriterHandler{
		handler:   h,
		formatter: w.GetFormatter(),
		writer:    w.writer,
		mutex:     w.mutex,
		pool:      w.pool,
	}
}

func (w *WriterHandler) WithGroup(name string) slog.Handler {
	return w.withHandler(w.handler.WithGroup(name))
}

func (w *WriterHandler) WithAttrs(attr []slog.Attr) slog.Handler {
	return w.withHandler(w.handler.WithAttrs(attr))
}

func (w *WriterHandler) Handle(ctx context.Context, r slog.Record) error {
	if nil == w.writer {
		return errors.New("no writer for outputting record")
	}

	formatter := w.GetFormatter()

	if nil == formatter {
		return errors.New("no formatter for processing record")
	}

	var (
		record = NewLogRecord(ctx, &r, w.getAttributes)
		buffer = w.pool.Get()
	)

	defer buffer.Close()

	if err := formatter.Write(buffer, record); err != nil {
		return err
	}

	w.mutex.Lock()
	defer w.mutex.Unlock()

	if _, err := buffer.WriteTo(w.writer); err != nil {
		return err
	}

	return nil
}

var (
	_ slog.Handler       = (*WriterHandler)(nil)
	_ FormatAwareHandler = (*WriterHandler)(nil)
	_ io.Closer          = (*WriterHandler)(nil)
)
