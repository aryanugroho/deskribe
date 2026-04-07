# @deskribe/chi

Deskribe runtime adapter for [Chi](https://github.com/go-chi/chi). Captures route registrations automatically for documentation generation.

## About

This adapter wraps your `chi.Router`, using Chi's native `chi.Walk` function to traverse the full route tree at startup. When the `DESKRIBE_SCAN` environment variable is set to `true`, calling `Run()` walks the router, dumps all discovered routes to `.deskribe/api.json`, and exits gracefully instead of binding the HTTP listener.

## Installation

```bash
go get github.com/aryanugroho/deskribe/chi
```

## Usage

```go
package main

import (
    "net/http"

    "github.com/go-chi/chi/v5"
    deskribe "github.com/aryanugroho/deskribe/chi"
)

func main() {
    r := chi.NewRouter()
    app := deskribe.New(r)

    r.Get("/users", listUsers)
    r.Post("/users", createUser)
    r.Get("/orders/{id}", getOrder)

    app.Run(":8080")
}
```

**One wrapper added** — use `deskribe.New(r)` and call `app.Run()` instead of `http.ListenAndServe`.

## How It Works

1. `New()` wraps the `chi.Router`
2. When `Run()` is called:
   - **Normal mode:** Starts `http.ListenAndServe` normally
   - **Scan mode** (`DESKRIBE_SCAN=true`): Uses `chi.Walk` to traverse the entire route tree, writes `.deskribe/api.json`, and returns

## Scan Mode

```bash
DESKRIBE_SCAN=true go run main.go
deskribe generate
```

## Output Format

`.deskribe/api.json`:
```json
{
  "source": "chi",
  "spec": "openapi-3.x",
  "routes": [
    { "method": "GET", "path": "/users" },
    { "method": "POST", "path": "/users" },
    { "method": "GET", "path": "/orders/{id}" }
  ]
}
```

## Features

- Uses Chi's native `chi.Walk` — discovers all routes including nested sub-routers
- Zero overhead on actual HTTP request handling
- Scan mode for CI/CD — no live server required
- Compatible with Chi v5
