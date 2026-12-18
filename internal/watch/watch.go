package watch

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// Run calls task immediately, then again after each interval, until ctx is cancelled.
// A task error is logged and the loop continues. The caller closes over the work:
// electricity or water, logging, and Telegram. lookaheadDays stays with that caller.
func Run(ctx context.Context, interval time.Duration, task func(context.Context) error) error {
	if ctx == nil {
		slog.Error("watch context is nil")
		return fmt.Errorf("context is required")
	}
	slog.Info("watch context is set")
	if interval <= 0 {
		slog.Error("watch interval is not positive", "interval", interval)
		return fmt.Errorf("interval must be positive")
	}
	slog.Info("watch interval is positive", "interval", interval)
	if task == nil {
		slog.Error("watch task is nil")
		return fmt.Errorf("task is required")
	}
	slog.Info("watch task is set")

	for {
		if err := ctx.Err(); err != nil {
			slog.Info("watch stopped", "err", err)
			return err
		}
		slog.Info("watch context is active")

		slog.Info("watch task starting")
		if err := task(ctx); err != nil {
			slog.Error("watch task failed", "err", err)
		} else {
			slog.Info("watch task finished")
		}

		slog.Info("watch waiting", "interval", interval)
		slog.Info("==============================================")
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			stopped := timer.Stop()
			if stopped {
				slog.Info("watch timer stopped")
			} else {
				slog.Info("watch timer already fired")
				<-timer.C
			}
			slog.Info("watch stopped during wait", "err", ctx.Err())
			return ctx.Err()
		case <-timer.C:
			slog.Info("watch interval elapsed", "interval", interval)
		}
	}
}
