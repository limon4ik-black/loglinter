# loglinter

A Go linter that checks log messages from `log/slog` and `go.uber.org/zap` for style and security issues. Compatible with [golangci-lint](https://golangci-lint.run/) via the Module Plugin System.

## Rules

| Rule | Description | Example ❌ | Example ✅ |
|------|-------------|-----------|-----------|
| `lowercase` | Message must start with a lowercase letter | `"Starting server"` | `"starting server"` |
| `english-only` | Message must use ASCII characters only | `"запуск сервера"` | `"starting server"` |
| `no-special-chars` | No emoji, `! ? : ;` or repeated punctuation | `"done!!!"` | `"done"` |
| `no-sensitive` | No passwords, tokens, keys, etc. | `"password: " + pwd` | `"user authenticated"` |

## Supported loggers

- `log/slog`
- `go.uber.org/zap`
- `log` (standard library)

## Installation
```bash
git clone https://github.com/limon4ik-black/loglinter.git
cd loglinter
go build -o loglinter ./cmd/loglinter
```

## Usage

### Standalone
```bash
# run on a project
./loglinter ./...

# disable a rule
./loglinter -no-sensitive=false ./...

# add custom sensitive keywords
./loglinter -sensitive-patterns="mykey,internal_id" ./...
```

### With golangci-lint (Module Plugin)

1. Build the custom golangci-lint binary:
```bash
golangci-lint custom
```

2. Run it:
```bash
./custom-gcl run ./...
```

Config is in `.golangci.custom.yml`.

## Configuration flags

| Flag | Default | Description |
|------|---------|-------------|
| `-lowercase` | `true` | Check lowercase start |
| `-english-only` | `true` | Check English only |
| `-no-special-chars` | `true` | Check special characters |
| `-no-sensitive` | `true` | Check sensitive data |
| `-sensitive-patterns` | `""` | Comma-separated extra keywords |

## Running tests
```bash
go test ./loglinter/...
```

## Project structure
```
loglinter/
├── loglinter/          # analyzer + rules
│   ├── loglinter.go    # main analyzer
│   ├── lowercase.go
│   ├── english_only.go
│   ├── no_special_chars.go
│   ├── no_sensitive.go
│   └── testdata/       # analysistest input files
├── plugin/             # golangci-lint module plugin
├── cmd/loglinter/      # standalone binary
├── example/            # usage example
├── .custom-gcl.yml     # golangci-lint custom build config
└── .golangci.custom.yml # golangci-lint config for custom-gcl
```
