package config

import (
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	defaultLookahead = 14
	defaultInterval  = time.Hour
	defaultStateFile = "state/electricity.json"
)

// Config is one watch file from configs/. City, district, and neighbourhood keep the spelling the site expects.
type Config struct {
	Kind          string
	Endpoint      string
	City          string
	Districts     []District
	LookaheadDays int
	Interval      time.Duration
	StateFile     string
}

// District is one ilçe. Its streets live under its neighbourhoods.
type District struct {
	Name           string
	Neighbourhoods []Neighbourhood
}

// Neighbourhood is one mahalle and the streets to match in its response.
type Neighbourhood struct {
	Name    string
	Streets []string
}

type file struct {
	Kind          string         `yaml:"kind"`
	Endpoint      string         `yaml:"endpoint"`
	City          string         `yaml:"city"`
	Districts     []districtFile `yaml:"districts"`
	LookaheadDays int            `yaml:"lookaheadDays"`
	Interval      string         `yaml:"interval"`
	StateFile     string         `yaml:"stateFile"`
}

type districtFile struct {
	Name           string              `yaml:"name"`
	Neighbourhoods []neighbourhoodFile `yaml:"neighbourhoods"`
}

type neighbourhoodFile struct {
	Name    string   `yaml:"name"`
	Streets []string `yaml:"streets"`
}

// Load reads a YAML watch file and rejects a config that cannot be queried.
func Load(path string) (Config, error) {
	slog.Info("loading config", "path", path)

	body, err := os.ReadFile(path)
	if err != nil {
		slog.Error("config file read failed", "path", path, "err", err)
		return Config{}, err
	}
	slog.Info("config file read", "path", path, "bytes", len(body))

	var raw file
	if err := yaml.Unmarshal(body, &raw); err != nil {
		slog.Error("config yaml unmarshal failed", "path", path, "err", err)
		return Config{}, err
	}
	slog.Info("config yaml unmarshaled", "path", path)

	kind := strings.TrimSpace(raw.Kind)
	if kind == "" {
		slog.Error("kind is empty")
		return Config{}, fmt.Errorf("kind is required")
	}
	slog.Info("kind is set", "kind", kind)

	endpoint := strings.TrimSpace(raw.Endpoint)
	if endpoint == "" {
		slog.Error("endpoint is empty")
		return Config{}, fmt.Errorf("endpoint is required")
	}
	slog.Info("endpoint is set", "endpoint", endpoint)
	parsed, err := url.ParseRequestURI(endpoint)
	if err != nil {
		slog.Error("endpoint is not a valid URL", "endpoint", endpoint, "err", err)
		return Config{}, fmt.Errorf("endpoint: %w", err)
	}
	slog.Info("endpoint parsed", "endpoint", endpoint)
	if parsed.Scheme == "" || parsed.Host == "" {
		slog.Error("endpoint is missing scheme or host", "endpoint", endpoint, "scheme", parsed.Scheme, "host", parsed.Host)
		return Config{}, fmt.Errorf("endpoint %q needs a scheme and a host", endpoint)
	}
	slog.Info("endpoint has scheme and host", "scheme", parsed.Scheme, "host", parsed.Host)

	city := strings.TrimSpace(raw.City)
	if city == "" {
		slog.Error("city is empty")
		return Config{}, fmt.Errorf("city is required")
	}
	slog.Info("city is set", "city", city)

	districts, err := districtsFrom(raw.Districts)
	if err != nil {
		slog.Error("districts rejected", "err", err)
		return Config{}, err
	}
	slog.Info("districts accepted", "count", len(districts))

	lookahead := raw.LookaheadDays
	if lookahead <= 0 {
		slog.Info("lookaheadDays missing or not positive, using default", "value", raw.LookaheadDays, "default", defaultLookahead)
		lookahead = defaultLookahead
	} else {
		slog.Info("lookaheadDays set", "lookaheadDays", lookahead)
	}

	intervalText := strings.TrimSpace(raw.Interval)
	var interval time.Duration
	if intervalText == "" {
		slog.Info("interval missing, using default", "default", defaultInterval)
		interval = defaultInterval
	} else {
		slog.Info("interval is set", "interval", intervalText)
		parsedInterval, err := time.ParseDuration(intervalText)
		if err != nil {
			slog.Error("interval parse failed", "interval", intervalText, "err", err)
			return Config{}, fmt.Errorf("interval: %w", err)
		}
		slog.Info("interval parsed", "interval", parsedInterval)
		if parsedInterval <= 0 {
			slog.Error("interval is not positive", "interval", parsedInterval)
			return Config{}, fmt.Errorf("interval must be positive")
		}
		slog.Info("interval is positive", "interval", parsedInterval)
		interval = parsedInterval
	}

	stateFile := strings.TrimSpace(raw.StateFile)
	if stateFile == "" {
		slog.Info("stateFile missing, using default", "default", defaultStateFile)
		stateFile = defaultStateFile
	} else {
		slog.Info("stateFile is set", "stateFile", stateFile)
	}

	cfg := Config{
		Kind:          kind,
		Endpoint:      endpoint,
		City:          city,
		Districts:     districts,
		LookaheadDays: lookahead,
		Interval:      interval,
		StateFile:     stateFile,
	}
	slog.Info("config loaded",
		"kind", cfg.Kind,
		"endpoint", cfg.Endpoint,
		"city", cfg.City,
		"lookaheadDays", cfg.LookaheadDays,
		"interval", cfg.Interval,
		"stateFile", cfg.StateFile,
	)
	for _, district := range cfg.Districts {
		for _, neighbourhood := range district.Neighbourhoods {
			slog.Info("watch place", "district", district.Name, "neighbourhood", neighbourhood.Name, "streets", neighbourhood.Streets)
		}
	}
	return cfg, nil
}

func districtsFrom(raw []districtFile) ([]District, error) {
	if len(raw) == 0 {
		slog.Error("districts list is empty")
		return nil, fmt.Errorf("at least one district is required")
	}
	slog.Info("districts list is present", "count", len(raw))

	kept := make([]District, 0, len(raw))
	for i, item := range raw {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			slog.Info("district name is blank", "index", i)
			continue
		}
		slog.Info("district name is set", "index", i, "district", name)
		neighbourhoods, err := neighbourhoodsFrom(name, item.Neighbourhoods)
		if err != nil {
			slog.Error("district neighbourhoods rejected", "district", name, "err", err)
			return nil, err
		}
		slog.Info("district neighbourhoods accepted", "district", name, "count", len(neighbourhoods))
		kept = append(kept, District{Name: name, Neighbourhoods: neighbourhoods})
	}
	if len(kept) == 0 {
		slog.Error("districts list has no usable name", "count", len(raw))
		return nil, fmt.Errorf("at least one district is required")
	}
	slog.Info("district names kept", "count", len(kept))
	return kept, nil
}

func neighbourhoodsFrom(district string, raw []neighbourhoodFile) ([]Neighbourhood, error) {
	if len(raw) == 0 {
		slog.Error("neighbourhoods list is empty", "district", district)
		return nil, fmt.Errorf("district %s needs a neighbourhood", district)
	}
	slog.Info("neighbourhoods list is present", "district", district, "count", len(raw))

	kept := make([]Neighbourhood, 0, len(raw))
	for i, item := range raw {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			slog.Info("neighbourhood name is blank", "district", district, "index", i)
			continue
		}
		slog.Info("neighbourhood name is set", "district", district, "index", i, "neighbourhood", name)
		streets, err := names("street", item.Streets)
		if err != nil {
			slog.Error("neighbourhood streets rejected", "district", district, "neighbourhood", name, "err", err)
			return nil, fmt.Errorf("neighbourhood %s: %w", name, err)
		}
		slog.Info("neighbourhood streets accepted", "district", district, "neighbourhood", name, "streets", streets)
		kept = append(kept, Neighbourhood{Name: name, Streets: streets})
	}
	if len(kept) == 0 {
		slog.Error("neighbourhoods list has no usable name", "district", district, "count", len(raw))
		return nil, fmt.Errorf("district %s needs a neighbourhood", district)
	}
	slog.Info("neighbourhood names kept", "district", district, "count", len(kept))
	return kept, nil
}

func names(label string, raw []string) ([]string, error) {
	kept := make([]string, 0, len(raw))
	for i, item := range raw {
		name := strings.TrimSpace(item)
		if name == "" {
			slog.Info(label+" entry is blank", "index", i)
			continue
		}
		slog.Info(label+" entry kept", "index", i, label, name)
		kept = append(kept, name)
	}
	if len(kept) == 0 {
		slog.Error(label+" list has no usable name", "count", len(raw))
		return nil, fmt.Errorf("at least one %s is required", label)
	}
	slog.Info(label+" names kept", "count", len(kept), label+"s", kept)
	return kept, nil
}
