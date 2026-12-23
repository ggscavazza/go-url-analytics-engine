package engine

import (
	"testing"
	"time"
)

func TestShortenResolveAndBatchedAnalytics(t *testing.T) {
	eng := New(64, 4, 20*time.Millisecond)
	code, err := eng.Shorten("https://github.com/ggscavazza")
	if err != nil {
		t.Fatalf("unexpected shorten error: %v", err)
	}

	for range 7 {
		target, ok := eng.Resolve(code)
		if !ok || target != "https://github.com/ggscavazza" {
			t.Fatalf("unexpected resolve result: ok=%v target=%s", ok, target)
		}
	}

	eng.Close()

	stats, ok := eng.Stats(code)
	if !ok {
		t.Fatalf("expected stats to exist")
	}
	if stats.TotalClicks != 7 {
		t.Fatalf("expected 7 flushed clicks, got %d", stats.TotalClicks)
	}
}

func TestShortenRejectsInvalidScheme(t *testing.T) {
	eng := New(8, 2, 10*time.Millisecond)
	defer eng.Close()

	if _, err := eng.Shorten("javascript:alert(1)"); err == nil {
		t.Fatalf("expected validation error for unsafe URL scheme")
	}
}
