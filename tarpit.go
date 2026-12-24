package tarpit

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultDelay is the default duration to sleep or trickle responses on 404 traps.
	DefaultDelay = 5 * time.Second

	// DefaultMaxConcurrent is the default cap on concurrent active tarpit requests.
	// Additional 404 requests beyond this limit return 404 immediately to prevent self-DoS.
	DefaultMaxConcurrent = 256

	trickleChunks = 8
)

// TrapKind identifies which tarpit behavior was triggered for a 404 request.
type TrapKind string

const (
	// TrapNotFound indicates a standard delayed 404 response.
	TrapNotFound TrapKind = "not_found"
	// TrapEnv indicates a fake .env response.
	TrapEnv TrapKind = "env"
	// TrapArchive indicates a trickle-streamed dummy archive response.
	TrapArchive TrapKind = "archive"
	// TrapDir indicates a fake HTML directory listing response.
	TrapDir TrapKind = "dir"
)

type config struct {
	delay          time.Duration
	maxConcurrent  int
	envTrap        bool
	archiveTrap    bool
	dirTrap        bool
	ignorePrefixes []string
	onTrap         func(r *http.Request, kind TrapKind)
	dummyEnv       string
	sem            chan struct{}
}

// Option configures the tarpit middleware.
type Option func(*config)

// WithDelay sets the sleep/trickle duration for tarpit responses.
// Non-positive durations are ignored, keeping the default delay.
func WithDelay(d time.Duration) Option {
	return func(c *config) {
		if d > 0 {
			c.delay = d
		}
	}
}

// WithMaxConcurrent caps the number of concurrent requests actively held in the tarpit.
// When the limit is reached, excess 404 requests return 404 immediately.
// Passing n <= 0 disables the concurrency limit.
func WithMaxConcurrent(n int) Option {
	return func(c *config) {
		c.maxConcurrent = n
	}
}

// WithEnvTrap enables or disables the fake .env response trap (enabled by default).
func WithEnvTrap(enabled bool) Option {
	return func(c *config) {
		c.envTrap = enabled
	}
}

// WithArchiveTrap enables or disables the dummy archive download trap (enabled by default).
func WithArchiveTrap(enabled bool) Option {
	return func(c *config) {
		c.archiveTrap = enabled
	}
}

// WithDirTrap enables or disables the fake HTML directory listing trap (enabled by default).
func WithDirTrap(enabled bool) Option {
	return func(c *config) {
		c.dirTrap = enabled
	}
}

// WithIgnorePrefixes skips all tarpit delays and traps for request paths starting
// with any of the given prefixes (e.g. "/api/", "/healthz").
func WithIgnorePrefixes(prefixes ...string) Option {
	return func(c *config) {
		for _, p := range prefixes {
			if p == "" {
				continue
			}
			if !strings.HasPrefix(p, "/") {
				p = "/" + p
			}
			c.ignorePrefixes = append(c.ignorePrefixes, p)
		}
	}
}

// WithOnTrap registers an optional callback invoked whenever a 404 request triggers a trap.
func WithOnTrap(fn func(r *http.Request, kind TrapKind)) Option {
	return func(c *config) {
		c.onTrap = fn
	}
}

func newConfig(opts []Option) config {
	cfg := config{
		delay:         DefaultDelay,
		maxConcurrent: DefaultMaxConcurrent,
		envTrap:       true,
		archiveTrap:   true,
		dirTrap:       true,
		dummyEnv:      buildDummyEnv(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.maxConcurrent > 0 {
		cfg.sem = make(chan struct{}, cfg.maxConcurrent)
	}
	return cfg
}

func (c *config) isIgnored(urlPath string) bool {
	for _, prefix := range c.ignorePrefixes {
		if strings.HasPrefix(urlPath, prefix) {
			return true
		}
	}
	return false
}

func (c *config) notify(r *http.Request, kind TrapKind) {
	if c.onTrap != nil {
		c.onTrap(r, kind)
	}
}

func (c *config) handle404(w http.ResponseWriter, r *http.Request, writeOriginal404 func()) {
	if c.sem != nil {
		select {
		case c.sem <- struct{}{}:
			defer func() { <-c.sem }()
		default:
			writeOriginal404()
			return
		}
	}

	isGetOrHead := r.Method == http.MethodGet || r.Method == http.MethodHead
	isHead := r.Method == http.MethodHead

	if isGetOrHead && c.envTrap && isEnvRequest(r.URL.Path) {
		c.notify(r, TrapEnv)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if isHead {
			w.Header().Set("Content-Length", strconv.Itoa(len(c.dummyEnv)))
			flushHeaderOnly(w, http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, c.dummyEnv)
		return
	}

	if isGetOrHead && c.archiveTrap && isArchiveRequest(r.URL.Path) {
		c.notify(r, TrapArchive)
		data := dummyArchiveForPath(r.URL.Path)
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", archiveContentDisposition(r.URL.Path))
		if isHead {
			sleep(r.Context(), c.delay)
			w.Header().Set("Content-Length", strconv.Itoa(len(data)))
			flushHeaderOnly(w, http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusOK)
		trickleWrite(r.Context(), w, data, c.delay)
		return
	}

	if isGetOrHead && c.dirTrap && isDirTrapRequest(r.URL.Path) {
		c.notify(r, TrapDir)
		sleep(r.Context(), c.delay)
		listing := generateDummyDirListing(r.URL.Path)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if isHead {
			w.Header().Set("Content-Length", strconv.Itoa(len(listing)))
			flushHeaderOnly(w, http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, listing)
		return
	}

	c.notify(r, TrapNotFound)
	sleep(r.Context(), c.delay)
	writeOriginal404()
}

func flushHeaderOnly(w http.ResponseWriter, statusCode int) {
	w.WriteHeader(statusCode)
	if gw, ok := w.(interface{ WriteHeaderNow() }); ok {
		gw.WriteHeaderNow()
	}
}

func sleep(ctx context.Context, d time.Duration) {
	if d <= 0 {
		return
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
	}
}

func trickleWrite(ctx context.Context, w http.ResponseWriter, data []byte, totalDelay time.Duration) {
	if len(data) == 0 || totalDelay <= 0 {
		_, _ = w.Write(data)
		return
	}

	chunks := trickleChunks
	if len(data) < chunks {
		chunks = len(data)
	}
	chunkSize := (len(data) + chunks - 1) / chunks
	stepDelay := totalDelay / time.Duration(chunks)
	rc := http.NewResponseController(w)

	var slept time.Duration
	for i := 0; i < chunks; i++ {
		wait := stepDelay
		if i == chunks-1 {
			wait = totalDelay - slept
		}
		sleep(ctx, wait)
		slept += wait
		if ctx.Err() != nil {
			return
		}

		start := i * chunkSize
		end := start + chunkSize
		if end > len(data) {
			end = len(data)
		}
		if start < end {
			if _, err := w.Write(data[start:end]); err != nil {
				return
			}
			_ = rc.Flush()
		}
	}
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func randomName(minLen, maxLen int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	lenByte := make([]byte, 1)
	_, _ = rand.Read(lenByte)
	length := minLen + int(lenByte[0])%(maxLen-minLen+1)

	b := make([]byte, length)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = charset[int(b[i])%len(charset)]
	}
	return string(b)
}

