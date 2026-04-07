# @deskribe/gin

Deskribe runtime adapter for [Gin](https://github.com/gin-gonic/gin). Captures route registrations automatically for documentation generation.

## About

This adapter wraps your `gin.Engine`, transparently recording every route registered via `GET`, `POST`, `PUT`, and `DELETE`. When the `DESKRIBE_SCAN` environment variable is set to `true`, calling `Run()` dumps all captured routes to `.deskribe/api.json` and exits gracefully instead of starting the HTTP listener.

## Installation

```bash
go get github.com/aryanugroho/deskribe/gin
```

## Usage

```go
package main

import (
    "github.com/gin-gonic/gin"
    deskribe "github.com/aryanugroho/deskribe/gin"
)

func main() {
    engine := gin.Default()
    app := deskribe.New(engine)

    app.GET("/users", listUsers)
    app.POST("/users", createUser)
    app.GET("/orders/:id", getOrder)

    app.Run(":8080")
}
```

**One wrapper added** — `deskribe.New(engine)` instead of using `engine` directly.

## How It Works

1. `New()` wraps the `gin.Engine`, intercepting `GET/POST/PUT/DELETE` calls to record `{ method, path }`
2. When `Run()` is called:
   - **Normal mode:** Gin starts normally — zero overhead on request handling
   - **Scan mode** (`DESKRIBE_SCAN=true`): Writes `.deskribe/api.json` and returns without binding the listener

## Scan Mode

```bash
DESKRIBE_SCAN=true go run main.go
deskribe generate
```

## Output Format

`.deskribe/api.json`:
```json
{
  "source": "gin",
  "spec": "openapi-3.x",
  "routes": [
    { "method": "GET", "path": "/users" },
    { "method": "POST", "path": "/users" },
    { "method": "GET", "path": "/orders/:id" }
  ]
}
```

## Features

- Zero overhead on actual HTTP request handling
- Captures GET, POST, PUT, DELETE routes
- Scan mode for CI/CD — no live server required
- Preserves full Gin middleware chain compatibility
