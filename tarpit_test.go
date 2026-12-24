package tarpit

import "testing"

func TestDefaultDelayAndConfigIsolation(t *testing.T) {
	cfg := newConfig(nil)
	if cfg.delay != DefaultDelay {
		t.Fatalf("expected default delay %v, got %v", DefaultDelay, cfg.delay)
	}
	if cfg.maxConcurrent != DefaultMaxConcurrent {
		t.Fatalf("expected default maxConcurrent %d, got %d", DefaultMaxConcurrent, cfg.maxConcurrent)
	}

	cfgZero := newConfig([]Option{WithDelay(0), WithMaxConcurrent(0)})
	if cfgZero.delay != DefaultDelay {
		t.Fatalf("expected default delay %v for 0, got %v", DefaultDelay, cfgZero.delay)
	}
	if cfgZero.sem != nil {
		t.Fatal("expected nil semaphore when maxConcurrent <= 0")
	}

	cfg2 := newConfig(nil)
	if cfg.dummyEnv == cfg2.dummyEnv {
		t.Fatal("expected each middleware config instance to get distinct randomized .env credentials")
	}
}
