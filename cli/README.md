# Deskribe CLI

The core command-line tool for Deskribe. Written in Go using [Cobra](https://github.com/spf13/cobra) and [Viper](https://github.com/spf13/viper).

## About

The CLI is the engine that powers Deskribe. It auto-detects your tech stack, orchestrates runtime adapters and static parsers, generates a unified `deskribe.json` specification, detects structural drift, and serves a local documentation portal.

## Prerequisites

- **Go** 1.21+

## Installation

```bash
# From source
cd cli
go install .

# Or build a binary
go build -o deskribe
```

## Commands

| Command | Description |
|---|---|
| `deskribe init` | Auto-detect stack and generate `deskribe.config.json` |
| `deskribe generate` | Run adapters + parsers, produce `deskribe.json` |
| `deskribe diff` | Compare current spec against `HEAD` in git |
| `deskribe push` | Upload `deskribe.json` to the Deskribe portal |
| `deskribe serve` | Local docs server at `http://localhost:4040` |

## Usage

```bash
# Initialize config in your project
deskribe init

# Generate spec (with optional runtime adapter execution)
deskribe generate --cmd "go run main.go"

# Check for drift
deskribe diff

# Push to portal
deskribe push

# Browse locally
deskribe serve --port 4040
```

## Features

- **Auto-Detection Engine** (`pkg/detect`) — Scans for `go.mod`, `package.json`, `schema.prisma`, `sqlc.yaml` to identify your stack
- **Prisma Parser** (`pkg/provider/prisma`) — Extracts models, fields, relations, and indexes from `schema.prisma`
- **SQL Parser** (`pkg/provider/sql`) — Extracts tables, foreign keys, and indexes from `.sql` migration files
- **Drift Engine** (`pkg/drift`) — Structural diff algorithm comparing two `DeskribeSpec` instances
- **Orchestrator** (`cmd/generate.go`) — Spawns your app with `DESKRIBE_SCAN=true`, collects adapter output, merges with parser output
- **Local Portal** (`cmd/serve.go`) — Renders API routes table + Mermaid ER diagram in the browser

## Running Tests

```bash
go test -v ./...
```

## Project Structure

```
cli/
├── main.go
├── cmd/
│   ├── root.go        → Cobra root command + Viper config
│   ├── init.go        → Stack detection + config generation
│   ├── generate.go    → Orchestrator (adapters + parsers → deskribe.json)
│   ├── diff.go        → Drift detection via git
│   ├── push.go        → HTTP POST to portal sync API
│   └── serve.go       → Local HTTP documentation server
└── pkg/
    ├── config/        → DeskribeConfig struct
    ├── detect/        → Stack auto-detection engine
    ├── drift/         → Structural diff algorithm
    ├── provider/      → Parser interface
    │   ├── prisma/    → Prisma schema parser
    │   └── sql/       → SQL migration parser
    └── spec/          → Domain models (DeskribeSpec, APISpec, DatabaseSpec)
```
