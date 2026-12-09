package config

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadElectricityFile(t *testing.T) {
	logs := captureLogs(t)

	cfg, err := Load(filepath.Join("..", "..", "configs", "electricity.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Kind != "electricity" {
		t.Fatalf("kind %q", cfg.Kind)
	}
	if cfg.Endpoint != "https://www.sedas.com/Home/PostPlannedListAll" {
		t.Fatalf("endpoint %q", cfg.Endpoint)
	}
	if cfg.City != "KOCAELİ" {
		t.Fatalf("city %q", cfg.City)
	}
	if len(cfg.Districts) != 1 || cfg.Districts[0].Name != "DERİNCE" {
		t.Fatalf("districts %#v", cfg.Districts)
	}
	places := cfg.Districts[0].Neighbourhoods
	if len(places) != 1 || places[0].Name != "MERSINCIK" {
		t.Fatalf("neighbourhoods %#v", places)
	}
	if len(places[0].Streets) != 1 || places[0].Streets[0] != "Semih" {
		t.Fatalf("streets %#v", places[0].Streets)
	}
	if cfg.LookaheadDays != 14 {
		t.Fatalf("lookahead %d", cfg.LookaheadDays)
	}
	if cfg.Interval != time.Hour {
		t.Fatalf("interval %s", cfg.Interval)
	}
	if cfg.StateFile != "state/electricity.json" {
		t.Fatalf("state file %q", cfg.StateFile)
	}

	text := logs.String()
	for _, line := range []string{
		"kind is set",
		"endpoint has scheme and host",
		"city is set",
		"district name is set",
		"neighbourhood name is set",
		"street entry kept",
		"lookaheadDays set",
		"interval is positive",
		"stateFile is set",
		"config loaded",
		"KOCAELİ",
		"DERİNCE",
		"MERSINCIK",
		"Semih",
	} {
		if !strings.Contains(text, line) {
			t.Fatalf("log missing %q\n%s", line, text)
		}
	}
}

func TestLoadAppliesDefaults(t *testing.T) {
	logs := captureLogs(t)
	path := writeConfig(t, `
kind: electricity
endpoint: https://www.sedas.com/Home/PostPlannedListAll
city: KOCAELİ
districts:
  - name: DERİNCE
    neighbourhoods:
      - name: MERSINCIK
        streets:
          - "  Semih  "
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LookaheadDays != 14 || cfg.Interval != time.Hour || cfg.StateFile != "state/electricity.json" {
		t.Fatalf("defaults not applied: %+v", cfg)
	}
	if cfg.Districts[0].Neighbourhoods[0].Streets[0] != "Semih" {
		t.Fatalf("street %q", cfg.Districts[0].Neighbourhoods[0].Streets[0])
	}
	text := logs.String()
	for _, line := range []string{
		"lookaheadDays missing or not positive, using default",
		"interval missing, using default",
		"stateFile missing, using default",
	} {
		if !strings.Contains(text, line) {
			t.Fatalf("log missing %q\n%s", line, text)
		}
	}
}

func TestLoadRejectsEmptyWatch(t *testing.T) {
	logs := captureLogs(t)
	path := writeConfig(t, `
kind: electricity
endpoint: https://www.sedas.com/Home/PostPlannedListAll
city: " "
districts: []
streets:
  - " "
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(logs.String(), "city is empty") {
		t.Fatalf("log %s", logs.String())
	}
}

func TestLoadRejectsBadInterval(t *testing.T) {
	logs := captureLogs(t)
	path := writeConfig(t, `
kind: electricity
endpoint: https://www.sedas.com/Home/PostPlannedListAll
city: KOCAELİ
districts:
  - name: DERİNCE
    neighbourhoods:
      - name: MERSINCIK
        streets:
          - Semih
interval: weekly
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(logs.String(), "interval parse failed") {
		t.Fatalf("log %s", logs.String())
	}
}

func TestLoadSkipsBlankDistrictAndKeepsTheRest(t *testing.T) {
	logs := captureLogs(t)
	path := writeConfig(t, `
kind: electricity
endpoint: https://www.sedas.com/Home/PostPlannedListAll
city: KOCAELİ
districts:
  - name: " "
  - name: İZMİT
    neighbourhoods:
      - name: MERSINCIK
        streets:
          - Semih
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Districts) != 1 || cfg.Districts[0].Name != "İZMİT" {
		t.Fatalf("districts %#v", cfg.Districts)
	}
	text := logs.String()
	if !strings.Contains(text, "district name is blank") || !strings.Contains(text, "İZMİT") {
		t.Fatalf("log %s", text)
	}
}

func TestLoadKeepsStreetsUnderTheirNeighbourhood(t *testing.T) {
	captureLogs(t)
	path := writeConfig(t, `
kind: electricity
endpoint: https://www.sedas.com/Home/PostPlannedListAll
city: KOCAELİ
districts:
  - name: DERİNCE
    neighbourhoods:
      - name: MERSINCIK
        streets:
          - Semih
          - Ahmet
      - name: ÇINARLI
        streets:
          - Başka
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	places := cfg.Districts[0].Neighbourhoods
	if places[0].Name != "MERSINCIK" || len(places[0].Streets) != 2 || places[0].Streets[1] != "Ahmet" {
		t.Fatalf("mersincik %#v", places[0])
	}
	if places[1].Name != "ÇINARLI" || len(places[1].Streets) != 1 || places[1].Streets[0] != "Başka" {
		t.Fatalf("cinarli %#v", places[1])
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

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "watch.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
