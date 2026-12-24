# yes-tarpit

A lightweight defensive HTTP tarpit middleware for Go (`net/http` and `gin`) designed to waste automated scanner and bot resources—without hacking anyone.

## What It Does

When your server receives automated bot/scanner traffic probing for non-existent paths:

1. **Non-existent files (`404`)** — Sleeps for a configured duration (default `5s`, respecting request context cancellation) before returning `404 Not Found`.
2. **`.env` probes** — If a `404` request path ends in `.env`, returns `200 OK` immediately with a generated dummy `.env` file (`API_KEY`, `AI_TOKEN`, `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`). Credentials are randomized once per program run.
3. **Database / backup archive probes** — If a `404` request path ends in an archive extension (`.tar.gz`, `.tar.bz2`, `.zip`, ...), returns `200 OK` immediately with a `Content-Disposition: attachment` download of an embedded ~1 MB gzipped payload that decompresses to 1 GiB of zeros.
4. **Directory listing traps** — If a `404` request path contains common probe keywords (`code`, `backups`, `backup`, `admin`, ...), sleeps for the configured duration and returns `200 OK` with an Apache-style `Index of` HTML listing. Root-level paths show an initial folder structure (`backups/`, `config/`, `db_dumps/`, `secrets/`), while sub-paths generate 2 random 4–12 character folders to keep crawlers looping.

> Legitimate routes that return `200` (or anything other than `404`) pass through untouched.

## Installation

```bash
go get github.com/angelk/yes-tarpit
```

## Usage

### `net/http`

```go
package main

import (
	"net/http"
	"time"

	tarpit "github.com/angelk/yes-tarpit"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	handler := tarpit.HTTPMiddleware(tarpit.WithDelay(5 * time.Second))(mux)
	http.ListenAndServe(":8080", handler)
}
```

### Gin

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
	r.NoRoute(tarpit.GinMiddleware(tarpit.WithDelay(5 * time.Second)))
	r.Run(":8080")
}
```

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
