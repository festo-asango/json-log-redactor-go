# json-log-redactor-go

[![CI](https://github.com/festo-asango/json-log-redactor-go/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/festo-asango/json-log-redactor-go/actions/workflows/ci.yml)

A small streaming command-line tool that reads newline-delimited JSON (JSONL) logs on stdin and redacts sensitive fields before the logs are shared or stored. Everything else in each event is preserved.

## What gets redacted

Any object key matching one of these names (case-insensitive, `-` treated as `_`) has its value replaced with `[REDACTED]`, at any nesting depth and inside arrays:

`password`, `passwd`, `token`, `access_token`, `authorization`, `email`, `secret`

## Usage

```sh
go run ./cmd/log-redact < sample.jsonl
```

Input:

```json
{"level":"info","user":"sam","access_token":"replace-me","message":"started"}
```

Output:

```json
{"access_token":"[REDACTED]","level":"info","message":"started","user":"sam"}
```

Notes:

- Output keys are sorted alphabetically because records are re-encoded with Go's `encoding/json`.
- An invalid JSON line stops the run with exit code `2` and a message on stderr.
- Lines up to 4 MiB are supported.

## Development

Requires Go 1.22 or newer.

```sh
go vet ./...
go test -race ./...
```

CI runs formatting, vet and tests on Go 1.22 and 1.24.
