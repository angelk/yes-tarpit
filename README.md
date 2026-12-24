# yes-tarpit

A lightweight defensive HTTP tarpit middleware for Go (`net/http` and `gin`) designed to waste automated scanner and bot resources—without hacking anyone.

## What It Does

When your server receives automated bot/scanner traffic probing for non-existent paths:

1. **Non-existent files (`404`)** — Sleeps for a configured duration (default `5s`, respecting request context cancellation) before returning the original `404 Not Found` headers and body.
2. **`.env` probes (`GET`/`HEAD`)** — If a `404` request targets `.env` or `.env.*` (case-insensitive, e.g. `/.env`, `/.env.local`, `/prod.env`), returns `200 OK` immediately with a generated dummy `.env` file (`API_KEY`, `AI_TOKEN`, `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`). Credentials are randomized per middleware instance.
3. **Database / backup archive probes (`GET`/`HEAD`)** — If a `404` request path ends in an archive extension (`.tar.gz`, `.zip`, `.tar`, `.gz`, ...), returns `200 OK` with `Content-Disposition: attachment` and trickle-streams a compact (~24 KiB) in-memory archive over the configured delay that decompresses to 8 MiB of zeros (matching `.zip`, `.tar.gz`/`.tgz`, `.tar`, and `.gz` formats natively). Disconnecting early aborts streaming immediately.
4. **Directory listing traps (`GET`/`HEAD`)** — If a `404` request path contains a common probe path segment (`code`, `backups`, `backup`, `admin`, `wp-admin`, `.git`, ...), sleeps for the configured duration and returns `200 OK` with an HTML-escaped Apache-style `Index of` listing. Root-level paths show an initial folder structure (`backups/`, `config/`, `db_dumps/`, `secrets/`), while sub-paths generate 2 random 4–12 character folders to keep crawlers looping.
5. **Self-DoS protection** — Caps concurrent tarpitted connections (default `256`); excess `404` traffic during a flood falls back to an immediate `404`.

> Legitimate routes that return `200` (or anything other than `404`) pass through untouched, preserving `http.Flusher`, `http.Hijacker`, and `http.ResponseController` (`Unwrap`).

## Installation

```bash
go get github.com/angelk/yes-tarpit
```

## Usage

### `net/http`

```go
package main

import (
	"log"
	"net/http"
	"time"

	tarpit "github.com/angelk/yes-tarpit"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	handler := tarpit.HTTPMiddleware(
		tarpit.WithDelay(5*time.Second),
		tarpit.WithMaxConcurrent(256),
		tarpit.WithIgnorePrefixes("/api/"),
		tarpit.WithOnTrap(func(r *http.Request, kind tarpit.TrapKind) {
			log.Printf("tarpit [%s]: %s %s from %s", kind, r.Method, r.URL.Path, r.RemoteAddr)
		}),
	)(mux)

	http.ListenAndServe(":8080", handler)
}
```

### Gin

Register `GinMiddleware` once via `r.Use(...)`—it intercepts unmatched `404` routes, `r.StaticFS` misses, and route handler `404`s without needing `r.NoRoute`:

```go
package main

import (
	"time"

	"github.com/gin-gonic/gin"
	tarpit "github.com/angelk/yes-tarpit"
)

func main() {
	r := gin.New()
	r.Use(tarpit.GinMiddleware(tarpit.WithDelay(5 * time.Second)))
	r.Run(":8080")
}
```

## Options

| Option | Default | Description |
| --- | --- | --- |
| `WithDelay(d)` | `5s` | Sleep / trickle duration for delayed traps and `404`s |
| `WithMaxConcurrent(n)` | `256` | Max concurrent tarpitted requests (`<= 0` disables limit) |
| `WithEnvTrap(bool)` | `true` | Toggle fake `.env` responses |
| `WithArchiveTrap(bool)` | `true` | Toggle trickle-streamed dummy archive responses |
| `WithDirTrap(bool)` | `true` | Toggle fake HTML directory listings |
| `WithIgnorePrefixes(prefixes...)` | none | Bypass tarpit completely for matching URL path prefixes |
| `WithOnTrap(func(r, kind))` | `nil` | Callback invoked with `TrapNotFound`, `TrapEnv`, `TrapArchive`, or `TrapDir` |

## Test Servers

Sample servers with real static files are included in [testserver/](file:///app/yes-tarpit/testserver) (configured with a `3s` delay):

**`net/http`:**
```bash
go run ./testserver/http
```

**Gin:**
```bash
go run ./testserver/gin
```
