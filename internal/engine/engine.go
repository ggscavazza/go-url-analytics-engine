package engine

import (
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const base62 = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// EncodeBase62 encodes a positive integer into a compact Base62 slug.
func EncodeBase62(n uint64) string {
	if n == 0 {
		return "0"
	}
	var buf [16]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = base62[n%62]
		n /= 62
	}
	return string(buf[i:])
}

// ClickEvent represents one asynchronous redirect click event.
type ClickEvent struct {
	Code      string
	Timestamp time.Time
}

// Stats holds aggregated analytics for a shortened URL.
type Stats struct {
	Code        string `json:"code"`
	TargetURL   string `json:"target_url"`
	TotalClicks int64  `json:"total_clicks"`
}

// Engine manages shortened URLs and flushes click telemetry in batches.
type Engine struct {
	mu      sync.RWMutex
	seq     atomic.Uint64
	urls    map[string]string
	clicks  map[string]int64
	events  chan ClickEvent
	done    chan struct{}
	batchSz int
}

// New creates an Engine with a buffered click channel and background batch flusher.
func New(bufferSize, batchSize int, flushInterval time.Duration) *Engine {
	if bufferSize < 1 {
		bufferSize = 1024
	}
	if batchSize < 1 {
		batchSize = 32
	}
	e := &Engine{
		urls:    make(map[string]string),
		clicks:  make(map[string]int64),
		events:  make(chan ClickEvent, bufferSize),
		done:    make(chan struct{}),
		batchSz: batchSize,
	}
	go e.runFlusher(flushInterval)
	return e
}

// Shorten registers a target URL and returns its Base62 short code.
func (e *Engine) Shorten(targetURL string) (string, error) {
	trimmed := strings.TrimSpace(targetURL)
	if !strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://") {
		return "", errors.New("target URL must start with http:// or https://")
	}
	code := EncodeBase62(10_000 + e.seq.Add(1))
	e.mu.Lock()
	e.urls[code] = trimmed
	e.mu.Unlock()
	return code, nil
}

// Resolve returns the target URL and enqueues an async click event without blocking.
func (e *Engine) Resolve(code string) (string, bool) {
	e.mu.RLock()
	target, ok := e.urls[code]
	e.mu.RUnlock()
	if !ok {
		return "", false
	}
	select {
	case e.events <- ClickEvent{Code: code, Timestamp: time.Now().UTC()}:
	default:
		// Drop telemetry instead of stalling redirect latency under extreme backpressure.
	}
	return target, true
}

// Stats returns click counts for the given short code.
func (e *Engine) Stats(code string) (Stats, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	target, ok := e.urls[code]
	if !ok {
		return Stats{}, false
	}
	return Stats{Code: code, TargetURL: target, TotalClicks: e.clicks[code]}, true
}

// Close stops accepting new clicks and drains pending batches cleanly.
func (e *Engine) Close() {
	close(e.events)
	<-e.done
}

func (e *Engine) runFlusher(interval time.Duration) {
	defer close(e.done)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	batch := make([]ClickEvent, 0, e.batchSz)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		e.mu.Lock()
		for _, ev := range batch {
			e.clicks[ev.Code]++
		}
		e.mu.Unlock()
		batch = batch[:0]
	}

	for {
		select {
		case ev, ok := <-e.events:
			if !ok {
				flush()
				return
			}
			batch = append(batch, ev)
			if len(batch) >= e.batchSz {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}
