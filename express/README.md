# @deskribe/express

Deskribe runtime adapter for [Express.js](https://expressjs.com/). Captures route registrations automatically for documentation generation.

## About

This adapter wraps your Express application, transparently recording every route registration (`GET`, `POST`, `PUT`, `DELETE`, `PATCH`). When the `DESKRIBE_SCAN` environment variable is set to `true`, instead of starting the HTTP server it dumps all captured routes to `.deskribe/api.json` and exits — enabling the Deskribe CLI to collect your API spec without running your full application.

## Installation

```bash
npm install @deskribe/express
```

## Usage

```ts
import express from 'express';
import { wrap } from '@deskribe/express';

const app = wrap(express());

app.get('/users', (req, res) => res.json([]));
app.post('/users', (req, res) => res.status(201).json({}));
app.get('/orders/:id', (req, res) => res.json({}));

app.listen(3000);
```

That's it. **One line changed** (`wrap(express())` instead of `express()`).

## How It Works

1. `wrap()` intercepts route method calls and records `{ method, path }` metadata
2. When `app.listen()` is called:
   - **Normal mode:** Express starts normally — zero overhead
   - **Scan mode** (`DESKRIBE_SCAN=true`): Writes `.deskribe/api.json` and exits immediately

## Scan Mode

```bash
# Generate the API spec without starting the server
DESKRIBE_SCAN=true node app.js

# Then run the Deskribe CLI
deskribe generate
```

## Output Format

`.deskribe/api.json`:
```json
{
  "source": "express",
  "spec": "openapi-3.x",
  "routes": [
    { "method": "GET", "path": "/users" },
    { "method": "POST", "path": "/users" },
    { "method": "GET", "path": "/orders/:id" }
  ]
}
```

## Features

- Zero runtime overhead in production
- Captures GET, POST, PUT, DELETE, PATCH routes
- Compatible with Express 4.x and 5.x
- Scan mode for CI/CD integration

## Development

```bash
npm install
npx tsc        # compile
```
