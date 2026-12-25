# Logging in Go (`log/slog`)

![The building blocks of slog: Logger, Handler and Record](images/logging-building-blocks.png)

`log/slog` is Go's built-in package for **structured logging**: each log line has a message **plus key-value pairs**, like `"id": "abc"`, instead of plain text only. That makes logs easy to search and filter, for example "show all errors for listing abc".

It has three building blocks, and every log line passes through all three:

```
our code → Logger → creates a Record → Handler → writes it out (terminal, file...)
```

## 1. Logger: what we call

The Logger is the part our code talks to. It has one method per level: `Debug`, `Info`, `Warn` and `Error`.

**Examples of loggers:** Go's older `log` package gives `*log.Logger` (plain text only; `log.Printf` uses a ready-made one), and `log/slog` gives `*slog.Logger` (structured, what this doc covers). Popular outside packages include `zap` and `zerolog`.

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

logger.Info("server started", "port", 8090)
logger.Error("failed to delete listing", "id", "abc", "error", "listing not found")
```

After the message, the arguments come in pairs: key, value, key, value.

### `With`: add the same fields to every line

```go
reqLog := logger.With("request_id", "r-123")
reqLog.Info("listing deleted", "id", "3f2a8c1e")
```

```json
{"time":"2026-12-25T17:30:00+05:30","level":"INFO","msg":"listing deleted","request_id":"r-123","id":"3f2a8c1e"}
```

`request_id` is added automatically to everything `reqLog` writes, so we don't repeat it on each line.

## 2. Handler: decides how and where it's written

The Handler takes each log line, **formats** it, and **writes** it somewhere. Go has two built in:

**`slog.NewTextHandler`:** easy for people to read, good while developing.

```go
logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
logger.Info("server started", "port", 8090)
```

```
time=2026-12-25T17:30:00+05:30 level=INFO msg="server started" port=8090
```

**`slog.NewJSONHandler`:** easy for tools to read, good in production (log dashboards can search it).

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
logger.Info("server started", "port", 8090)
```

```json
{"time":"2026-12-25T17:30:00+05:30","level":"INFO","msg":"server started","port":8090}
```

The Handler also decides **which levels are shown**. By default, `Debug` lines are hidden. To show them:

```go
slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
```

> **Not the same as an HTTP handler.** A slog Handler writes log lines; an HTTP handler answers requests. Same word, different jobs.

## 3. Record: one log event

Each call like `logger.Warn(...)` creates one **Record**: the data for that single log event, before it's formatted. It holds:

| Field | Example |
|---|---|
| Time | `2026-12-25T17:30:00+05:30` |
| Level | `WARN` |
| Message | `slow query` |
| Attributes (key-value pairs) | `ms = 1200` |

```go
logger.Warn("slow query", "ms", 1200)
```

The Logger builds this Record and hands it to the Handler, which turns it into text or JSON:

```json
{"time":"2026-12-25T17:30:00+05:30","level":"WARN","msg":"slow query","ms":1200}
```

We rarely touch Records directly. They matter when writing a **custom Handler**, which receives each Record and can read its fields.

## Levels: how important a log line is

![slog levels: Debug (-4), Info (0), Warn (4), Error (8), with Info circled as the default](images/logging-levels.png)

Every log line has a **level**, which says how important it is. Each level is just a number: the bigger the number, the more important.

| Level | Number | Meaning | Example |
|---|---|---|---|
| **Debug** | -4 | Details for us while fixing a problem | `logger.Debug("query built", "sql", query)` |
| **Info** | 0 | Normal things that happened | `logger.Info("server started", "port", 8090)` |
| **Warn** | 4 | Something odd, but the app still works | `logger.Warn("slow query", "ms", 1200)` |
| **Error** | 8 | Something failed | `logger.Error("failed to delete listing", "error", err)` |

### Which lines get printed?

We choose a **minimum level**, and only lines **at that level or above** are printed. That's the "Prints" arrow in the image: from the chosen level upwards.

The default minimum is **Info** (circled in the image), so:

- `Info`, `Warn` and `Error` are printed.
- `Debug` is **hidden**.

To change it, set `Level` on the Handler:

```go
// show everything, including Debug (useful while developing)
slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})

// show only Warn and Error (less noise in production)
slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelWarn})
```

| Minimum level | Debug | Info | Warn | Error |
|---|---|---|---|---|
| `LevelDebug` | ✅ | ✅ | ✅ | ✅ |
| `LevelInfo` (default) | ❌ | ✅ | ✅ | ✅ |
| `LevelWarn` | ❌ | ❌ | ✅ | ✅ |
| `LevelError` | ❌ | ❌ | ❌ | ✅ |

Think of a height bar at a ride: only lines **as tall as the bar or taller** get through. Set the bar low (Debug) and everything passes; set it high (Error) and only the most important lines pass.

**Why gaps of 4 between the numbers?** So there's room to add our own levels in between later, for example a level 2 between Info and Warn.

## Summary

Think of sending a letter:

| Block | What it is | Job | Letter example |
|---|---|---|---|
| **Logger** | A struct, `*slog.Logger`, that holds a Handler | What we call to log something | Us, writing the letter |
| **Record** | A struct, `slog.Record`, with `Time`, `Level`, `Message` and the key-value pairs | One log event's data | The letter itself |
| **Handler** | An interface, `slog.Handler`, with methods like `Handle(ctx, Record)`; `TextHandler` and `JSONHandler` are two ready-made types that implement it | Formats and writes it | The post office that delivers it |

Because Handler is an **interface**, we can swap the output (text, JSON, or our own custom Handler) without changing any `logger.Info(...)` calls, the same idea as `database/sql` working with any driver.

See also: [Context](context.md).
