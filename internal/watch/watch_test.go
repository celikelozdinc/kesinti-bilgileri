package watch

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunRepeatsUntilCancelled(t *testing.T) {
	logs := captureLogs(t)
	ctx, cancel := context.WithCancel(context.Background())
	var calls atomic.Int32
	err := Run(ctx, 20*time.Millisecond, func(context.Context) error {
		if calls.Add(1) == 2 {
			cancel()
		}
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err %v", err)
	}
	if calls.Load() < 2 {
		t.Fatalf("calls %d", calls.Load())
	}
	if !bytes.Contains(logs.Bytes(), []byte("watch interval elapsed")) {
		t.Fatalf("log %s", logs.String())
	}
	if !bytes.Contains(logs.Bytes(), []byte("watch stopped during wait")) && !bytes.Contains(logs.Bytes(), []byte("watch stopped")) {
		t.Fatalf("log %s", logs.String())
	}
}

func TestRunContinuesAfterTaskError(t *testing.T) {
	logs := captureLogs(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var calls atomic.Int32
	err := Run(ctx, 15*time.Millisecond, func(context.Context) error {
		if calls.Add(1) == 2 {
			cancel()
		}
		return errors.New("fetch failed")
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err %v", err)
	}
	if calls.Load() < 2 {
		t.Fatalf("calls %d", calls.Load())
	}
	if !bytes.Contains(logs.Bytes(), []byte("watch task failed")) {
		t.Fatalf("log %s", logs.String())
	}
}

func TestRunStopsBeforeTheFirstCall(t *testing.T) {
	logs := captureLogs(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	err := Run(ctx, time.Hour, func(context.Context) error {
		called = true
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err %v", err)
	}
	if called {
		t.Fatal("task ran")
	}
	if !bytes.Contains(logs.Bytes(), []byte("watch stopped")) {
		t.Fatalf("log %s", logs.String())
	}
}

func TestRunRejectsBadArguments(t *testing.T) {
	logs := captureLogs(t)
	if err := Run(nil, time.Hour, func(context.Context) error { return nil }); err == nil {
		t.Fatal("expected nil context error")
	}
	if err := Run(context.Background(), 0, func(context.Context) error { return nil }); err == nil {
		t.Fatal("expected interval error")
	}
	if err := Run(context.Background(), time.Hour, nil); err == nil {
		t.Fatal("expected nil task error")
	}
	text := logs.String()
	for _, line := range []string{"watch context is nil", "watch interval is not positive", "watch task is nil"} {
		if !bytes.Contains([]byte(text), []byte(line)) {
			t.Fatalf("missing %s in %s", line, text)
		}
	}
}

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &buf
}
