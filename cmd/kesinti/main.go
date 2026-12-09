package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/celikelozdinc/kesinti-bilgileri/internal/config"
	"github.com/celikelozdinc/kesinti-bilgileri/internal/sedas"
	"github.com/celikelozdinc/kesinti-bilgileri/internal/street"
)

// One shot: load configs/electricity.yaml, ask SEDAŞ, print the rows.
// state, telegram, and watch are not in this file.
func main() {
	path := flag.String("config", "configs/electricity.yaml", "watch file")
	flag.Parse()

	cfg, err := config.Load(*path)
	if err != nil {
		slog.Error("config load failed", "path", *path, "err", err)
		os.Exit(1)
	}
	slog.Info("config load succeeded", "path", *path, "city", cfg.City, "districts", len(cfg.Districts))

	loc, err := time.LoadLocation("Europe/Istanbul")
	if err != nil {
		slog.Error("timezone load failed", "err", err)
		os.Exit(1)
	}
	slog.Info("timezone loaded", "name", loc)
	now := time.Now().In(loc)
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	to := from.AddDate(0, 0, cfg.LookaheadDays)
	slog.Info("date window", "from", from.Format("2006-01-02"), "to", to.Format("2006-01-02"))

	client := &http.Client{Timeout: 60 * time.Second}
	for _, district := range cfg.Districts {
		for _, neighbourhood := range district.Neighbourhoods {
			rows, err := sedas.Fetch(context.Background(), client, sedas.Query{
				Endpoint:      cfg.Endpoint,
				City:          cfg.City,
				District:      district.Name,
				Neighbourhood: neighbourhood.Name,
				From:          from,
				To:            to,
			})
			if err != nil {
				slog.Error("fetch failed", "district", district.Name, "neighbourhood", neighbourhood.Name, "err", err)
				os.Exit(1)
			}
			slog.Info("fetch succeeded", "district", district.Name, "neighbourhood", neighbourhood.Name, "rows", len(rows))
			kept := 0
			for _, row := range rows {
				part, ok := matchedStreet(row.Streets, neighbourhood.Streets)
				if !ok {
					slog.Info("row dropped", "code", row.Code, "district", district.Name, "neighbourhood", neighbourhood.Name, "reason", "street")
					continue
				}
				slog.Info("row kept", "code", row.Code, "street", part, "date", row.Date, "start", row.Start, "end", row.End, "district", district.Name, "neighbourhood", neighbourhood.Name)
				kept++
			}
			slog.Info("rows kept", "district", district.Name, "neighbourhood", neighbourhood.Name, "kept", kept, "fetched", len(rows))
		}
	}
}

func matchedStreet(cell string, wanted []string) (string, bool) {
	for _, part := range strings.Split(cell, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			slog.Info("street part is blank")
			continue
		}
		slog.Info("street part is present", "part", part)
		for _, name := range wanted {
			if street.Same(name, part) {
				slog.Info("configured street matched", "wanted", name, "part", part)
				return part, true
			}
			slog.Info("configured street missed", "wanted", name, "part", part)
		}
	}
	slog.Info("row has no configured street")
	return "", false
}
