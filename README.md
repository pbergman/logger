# Logger

A lightweight Go logging library built on top of the standard library [`log/slog`](https://go.dev) package, bringing Monolog-inspired **channels**, **template-based line formatting**, and **threshold (fingers-crossed) buffering** while remaining 100% compatible with `slog.Handler` and `slog.Logger`.

## Installation

```bash
go get github.com/pbergman/logger/v4
```

## Features

* **Native `log/slog` Integration:** Embeds `*slog.Logger` and implements standard `slog.Handler` interfaces (`WithAttrs`, `WithGroup`, `slog.LogValuer`, `ReplaceAttr`, `AddSource`, and `slog.NewMultiHandler`).
* **Monolog-Style Channels:** Scope logs to channels (`app`, `app.db`, `app.http`) via `logger.New`, `WithChannel`, `WithSubChannel`, or `context.Context`.
* **Threshold Handler (Fingers-Crossed):** Buffers lower-severity records (such as `Debug` and `Info`) in a fixed-size FIFO queue and flushes them only when a record reaches the activation threshold (such as `Error`).
* **Template Line Formatter:** Customizable `text/template` formatting with built-in attribute helpers (`attr_text_print`, `attr_lookup`, `attr_format`).

## Quick Start

```go
package main

import (
	"log/slog"
	"os"

	"https://github.com"
)

func main() {
	file, err := os.OpenFile("/var/log/app.log", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0600)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	stdoutHandler := logger.NewWriterHandler(
		&slog.HandlerOptions{Level: slog.LevelInfo},
		os.Stdout,
		logger.NewLineFormatter(""),
	)

	// Buffer up to 10 Debug/Info records and flush them to file only when an Error occurs.
	fileHandler := logger.NewThresholdHandler(
		&slog.HandlerOptions{Level: slog.LevelError},
		10,
		logger.NewWriterHandler(
			&slog.HandlerOptions{Level: slog.LevelDebug},
			file,
			logger.NewLineFormatter(""),
		),
	)

	log := logger.New("main", slog.NewMultiHandler(stdoutHandler, fileHandler))

	log.Debug("connecting to database") // Buffered in memory
	log.Info("server started", "port", 8080)

	// Derive a sub-channel logger ("main.db") sharing the same handlers
	dbLog := log.WithSubChannel("db").With("driver", "postgres")
	dbLog.Debug("executing query", "sql", "SELECT 1")
	dbLog.Error("query failed", "err", "connection refused") // Flushes buffered Debug/Info logs to file
}
```

## Channels via `context.Context`

You can also attach or override channels per request using `context.Context`:

```go
ctx := logger.WithChannel(context.Background(), "http")
ctx = logger.WithSubChannel(ctx, "auth") // Channel becomes "http.auth"

log.InfoContext(ctx, "user authenticated", "user_id", 42)
```

## Custom Line Templates

`NewLineFormatter` uses Go's `text/template` and provides helper functions for formatting and inspecting `slog.Attr` slices:

| Template Function | Signature | Description |
| :--- | :--- | :--- |
| `attr_text_print` | `func([]slog.Attr) string` | Formats all attributes as `[key=value,group=[nested=val]]` |
| `attr_lookup` | `func([]slog.Attr, string) slog.Attr` | Looks up a nested attribute by dot-separated path (e.g. `"http.status"`) |
| `attr_format` | `func(slog.Attr) string` | Formats a single `slog.Attr` as `key=value` |

```go
formatter := logger.NewLineFormatter(
	"[{{ .Time.Format \"15:04:05\" }}] {{ .Channel }}.{{ .Level }}: {{ .Message }} ({{ attr_lookup .Attr \"http.status\" | attr_format }})\n",
)
```

## License

See [LICENSE](LICENSE) for details.