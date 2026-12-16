package telegram

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	apiRoot = "https://api.telegram.org"

	// StartedMessage is the acknowledgement sent once when the process starts.
	StartedMessage = "Kesinti takibi çalışıyor."
)

// Config is the bot token and the channel id from configs/telegram.yaml.
type Config struct {
	Token  string
	ChatID string
}

type file struct {
	Token  string       `yaml:"token"`
	ChatID scalarString `yaml:"chatID"`
}

// scalarString keeps a YAML number as text. An unquoted chat id is a number.
type scalarString string

func (s *scalarString) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.ScalarNode {
		slog.Error("telegram chatID is not a scalar", "kind", value.Kind)
		return fmt.Errorf("chatID must be a scalar")
	}
	slog.Info("telegram chatID scalar read")
	*s = scalarString(strings.TrimSpace(value.Value))
	return nil
}

// Bot posts to one channel. The token is never written to the log.
type Bot struct {
	token  string
	chatID string
	client *http.Client
	root   string
}

type apiResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
	ErrorCode   int    `json:"error_code"`
}

// Load reads configs/telegram.yaml. A missing file is an error.
func Load(path string) (Config, error) {
	slog.Info("loading telegram config", "path", path)
	path = strings.TrimSpace(path)
	if path == "" {
		slog.Error("telegram config path is empty")
		return Config{}, fmt.Errorf("telegram config path is required")
	}
	slog.Info("telegram config path is set", "path", path)

	body, err := os.ReadFile(path)
	if err != nil {
		slog.Error("telegram config read failed", "path", path, "err", err)
		return Config{}, err
	}
	slog.Info("telegram config read", "path", path, "bytes", len(body))

	var raw file
	if err := yaml.Unmarshal(body, &raw); err != nil {
		slog.Error("telegram config yaml unmarshal failed", "path", path, "err", err)
		return Config{}, err
	}
	slog.Info("telegram config yaml unmarshaled", "path", path)

	cfg := Config{Token: strings.TrimSpace(raw.Token), ChatID: string(raw.ChatID)}
	if err := validate(cfg); err != nil {
		slog.Error("telegram config rejected", "path", path, "err", err)
		return Config{}, err
	}
	slog.Info("telegram config accepted", "path", path, "chatID", cfg.ChatID)
	return cfg, nil
}

// New checks the credentials and keeps the HTTP client. A nil client is rejected.
func New(cfg Config, client *http.Client) (*Bot, error) {
	cfg.Token = strings.TrimSpace(cfg.Token)
	cfg.ChatID = strings.TrimSpace(cfg.ChatID)
	if err := validate(cfg); err != nil {
		slog.Error("telegram bot rejected", "err", err)
		return nil, err
	}
	slog.Info("telegram credentials accepted", "chatID", cfg.ChatID)
	if client == nil {
		slog.Error("telegram http client is nil")
		return nil, fmt.Errorf("http client is required")
	}
	slog.Info("telegram http client is set")
	return &Bot{token: cfg.Token, chatID: cfg.ChatID, client: client}, nil
}

// Started posts the process-start acknowledgement.
func (b *Bot) Started(ctx context.Context) error {
	slog.Info("telegram startup acknowledgement", "chatID", b.chatID)
	return b.Send(ctx, StartedMessage)
}

// Send posts one message. The caller decides when a startup note or an outage is sent.
func (b *Bot) Send(ctx context.Context, text string) error {
	if ctx == nil {
		slog.Error("telegram context is nil")
		return fmt.Errorf("context is required")
	}
	slog.Info("telegram context is set")
	text = strings.TrimSpace(text)
	if text == "" {
		slog.Error("telegram text is empty", "chatID", b.chatID)
		return fmt.Errorf("text is required")
	}
	slog.Info("telegram text is set", "chatID", b.chatID, "bytes", len(text))

	form := url.Values{}
	form.Set("chat_id", b.chatID)
	form.Set("text", text)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.endpoint(), strings.NewReader(form.Encode()))
	if err != nil {
		slog.Error("telegram request build failed", "chatID", b.chatID, "err", err)
		return err
	}
	slog.Info("telegram request built", "chatID", b.chatID)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := b.client.Do(req)
	if err != nil {
		slog.Error("telegram post failed", "chatID", b.chatID, "err", err)
		return err
	}
	slog.Info("telegram post returned", "chatID", b.chatID, "status", resp.StatusCode)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		slog.Error("telegram response read failed", "chatID", b.chatID, "err", err)
		return err
	}
	slog.Info("telegram response read", "chatID", b.chatID, "bytes", len(body))

	var parsed apiResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		slog.Error("telegram response json unmarshal failed", "chatID", b.chatID, "status", resp.StatusCode, "err", err)
		return err
	}
	slog.Info("telegram response json unmarshaled", "chatID", b.chatID, "ok", parsed.OK, "errorCode", parsed.ErrorCode)
	if !parsed.OK {
		slog.Error("telegram api rejected the message", "chatID", b.chatID, "status", resp.StatusCode, "errorCode", parsed.ErrorCode, "description", parsed.Description)
		return fmt.Errorf("telegram: %s", parsed.Description)
	}
	slog.Info("telegram message accepted", "chatID", b.chatID, "bytes", len(text))
	return nil
}

func (b *Bot) endpoint() string {
	root := b.root
	if root == "" {
		slog.Info("telegram api root is the default")
		root = apiRoot
	} else {
		slog.Info("telegram api root is overridden")
	}
	return root + "/bot" + b.token + "/sendMessage"
}

func validate(cfg Config) error {
	if cfg.Token == "" {
		slog.Error("telegram token is empty")
		return fmt.Errorf("token is required")
	}
	slog.Info("telegram token is set")
	if !strings.Contains(cfg.Token, ":") {
		slog.Error("telegram token has no separator")
		return fmt.Errorf("token is invalid")
	}
	slog.Info("telegram token has a separator")
	if cfg.ChatID == "" {
		slog.Error("telegram chatID is empty")
		return fmt.Errorf("chatID is required")
	}
	slog.Info("telegram chatID is set", "chatID", cfg.ChatID)
	if !strings.HasPrefix(cfg.ChatID, "-100") {
		slog.Error("telegram chatID is not a channel", "chatID", cfg.ChatID)
		return fmt.Errorf("chatID must start with -100")
	}
	slog.Info("telegram chatID is a channel", "chatID", cfg.ChatID)
	return nil
}
