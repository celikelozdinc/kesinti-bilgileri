package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/celikelozdinc/kesinti-bilgileri/internal/config"
	"github.com/celikelozdinc/kesinti-bilgileri/internal/state"
	"github.com/celikelozdinc/kesinti-bilgileri/internal/telegram"
	"github.com/celikelozdinc/kesinti-bilgileri/internal/watch"
)

// commit is set by the build: -ldflags "-X main.commit=<sha>".
var commit = "unknown"

func main() {
	slog.Info("BuildInfo", "commit", commit)

	configPath := flag.String("config", "configs/electricity.yaml", "watch file")
	telegramPath := flag.String("telegram", "configs/telegram.yaml", "telegram file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("config load failed", "path", *configPath, "err", err)
		os.Exit(1)
	}
	slog.Info("config load succeeded", "path", *configPath, "kind", cfg.Kind, "city", cfg.City, "districts", len(cfg.Districts))
	if cfg.Kind != "electricity" {
		slog.Error("watch kind is not electricity", "kind", cfg.Kind)
		os.Exit(1)
	}
	slog.Info("watch kind is electricity", "kind", cfg.Kind)

	client := &http.Client{Timeout: 60 * time.Second}
	tg, err := telegram.Load(*telegramPath)
	if err != nil {
		slog.Error("telegram load failed", "path", *telegramPath, "err", err)
		os.Exit(1)
	}
	slog.Info("telegram load succeeded", "path", *telegramPath, "chatID", tg.ChatID)
	bot, err := telegram.New(tg, client)
	if err != nil {
		slog.Error("telegram bot setup failed", "err", err)
		os.Exit(1)
	}
	slog.Info("telegram bot is ready", "chatID", tg.ChatID)

	store, err := state.Open(cfg.StateFile)
	if err != nil {
		slog.Error("state open failed", "path", cfg.StateFile, "err", err)
		os.Exit(1)
	}
	slog.Info("state open succeeded", "path", cfg.StateFile)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := bot.Started(ctx); err != nil {
		slog.Error("startup acknowledgement failed", "err", err)
	} else {
		slog.Info("startup acknowledgement sent")
	}

	err = watch.Run(ctx, cfg.Interval, func(ctx context.Context) error {
		return poll(ctx, cfg, store, bot, client, time.Now())
	})
	if errors.Is(err, context.Canceled) {
		slog.Info("watch ended", "err", err)
		return
	}
	slog.Error("watch ended", "err", err)
	os.Exit(1)
}
