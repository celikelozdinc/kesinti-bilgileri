package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/celikelozdinc/kesinti-bilgileri/internal/config"
	"github.com/celikelozdinc/kesinti-bilgileri/internal/sedas"
	"github.com/celikelozdinc/kesinti-bilgileri/internal/state"
	"github.com/celikelozdinc/kesinti-bilgileri/internal/street"
)

type notifier interface {
	Send(context.Context, string) error
}

func poll(ctx context.Context, cfg config.Config, store *state.File, send notifier, client *http.Client, now time.Time) error {
	loc, err := time.LoadLocation("Europe/Istanbul")
	if err != nil {
		slog.Error("timezone load failed", "err", err)
		return err
	}
	slog.Info("timezone loaded", "name", loc.String())
	local := now.In(loc)
	from := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	to := from.AddDate(0, 0, cfg.LookaheadDays)
	slog.Info("date window", "from", from.Format("2006-01-02"), "to", to.Format("2006-01-02"), "lookaheadDays", cfg.LookaheadDays)

	var failed error
	for _, district := range cfg.Districts {
		for _, neighbourhood := range district.Neighbourhoods {
			if err := ctx.Err(); err != nil {
				slog.Info("poll stopped", "err", err)
				return err
			}
			slog.Info("poll context is active", "district", district.Name, "neighbourhood", neighbourhood.Name)

			rows, err := sedas.Fetch(ctx, client, sedas.Query{
				Endpoint:      cfg.Endpoint,
				City:          cfg.City,
				District:      district.Name,
				Neighbourhood: neighbourhood.Name,
				From:          from,
				To:            to,
			})
			if err != nil {
				slog.Error("fetch failed", "district", district.Name, "neighbourhood", neighbourhood.Name, "err", err)
				failed = err
				continue
			}
			slog.Info("fetch succeeded", "district", district.Name, "neighbourhood", neighbourhood.Name, "rows", len(rows))

			kept := 0
			for _, row := range rows {
				part, ok := street.Match(row.Streets, neighbourhood.Streets)
				if !ok {
					slog.Info("row dropped", "code", row.Code, "district", district.Name, "neighbourhood", neighbourhood.Name, "reason", "street")
					continue
				}
				slog.Info("row kept", "code", row.Code, "street", part, "date", row.Date, "start", row.Start, "end", row.End, "district", district.Name, "neighbourhood", neighbourhood.Name)
				kept++
				if err := announce(ctx, store, send, row, district.Name, neighbourhood.Name, part); err != nil {
					slog.Error("announce failed", "code", row.Code, "err", err)
					failed = err
					continue
				}
				slog.Info("announce succeeded", "code", row.Code)
			}
			slog.Info("rows kept", "district", district.Name, "neighbourhood", neighbourhood.Name, "kept", kept, "fetched", len(rows))
		}
	}
	if failed != nil {
		slog.Error("poll finished with an error", "err", failed)
		return failed
	}
	slog.Info("poll finished")
	return nil
}

func announce(ctx context.Context, store *state.File, send notifier, row sedas.Outage, district, neighbourhood, matched string) error {
	code := strings.TrimSpace(row.Code)
	if code == "" {
		slog.Error("outage code is empty", "district", district, "neighbourhood", neighbourhood)
		return fmt.Errorf("outage code is required")
	}
	slog.Info("outage code is set", "code", code)

	fp := fingerprint(row)
	outcome, err := store.Compare(code, fp)
	if err != nil {
		slog.Error("outage compare failed", "code", code, "err", err)
		return err
	}
	slog.Info("outage compared", "code", code, "outcome", outcome)
	if outcome == state.OutcomeUnchanged {
		slog.Info("outage already announced", "code", code)
		return nil
	}
	slog.Info("outage will be announced", "code", code, "outcome", outcome)

	if err := send.Send(ctx, outageMessage(row, district, neighbourhood, matched)); err != nil {
		slog.Error("outage send failed", "code", code, "err", err)
		return err
	}
	slog.Info("outage sent", "code", code)
	if err := store.Commit(code, fp); err != nil {
		slog.Error("outage commit failed", "code", code, "err", err)
		return err
	}
	slog.Info("outage committed", "code", code)
	return nil
}

func outageMessage(row sedas.Outage, district, neighbourhood, matched string) string {
	return strings.Join([]string{
		"Planlı elektrik kesintisi",
		district + " " + neighbourhood,
		matched,
		row.Date + " " + row.Start + "–" + row.End,
		"Kod: " + strings.TrimSpace(row.Code),
	}, "\n")
}

func fingerprint(row sedas.Outage) string {
	seen := map[string]struct{}{}
	var keys []string
	for _, part := range strings.Split(row.Streets, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			slog.Info("fingerprint street part is blank")
			continue
		}
		slog.Info("fingerprint street part is present", "part", part)
		key := street.Key(part)
		if key == "" {
			slog.Info("fingerprint street key is empty", "part", part)
			continue
		}
		slog.Info("fingerprint street key is set", "part", part, "key", key)
		if _, ok := seen[key]; ok {
			slog.Info("fingerprint street key is duplicate", "key", key)
			continue
		}
		slog.Info("fingerprint street key is new", "key", key)
		seen[key] = struct{}{}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	fp := row.Date + "|" + row.Start + "|" + row.End + "|" + strings.Join(keys, ",")
	slog.Info("fingerprint built", "code", row.Code, "fingerprint", fp)
	return fp
}
