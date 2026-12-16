package telegram

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadReadsQuotedAndNumericChatID(t *testing.T) {
	logs := captureLogs(t)
	dir := t.TempDir()
	quoted := filepath.Join(dir, "quoted.yaml")
	if err := os.WriteFile(quoted, []byte("token: \"123456:abc\"\nchatID: \"-1005819762113\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(quoted)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "123456:abc" || cfg.ChatID != "-1005819762113" {
		t.Fatalf("cfg %#v", cfg)
	}

	numeric := filepath.Join(dir, "numeric.yaml")
	if err := os.WriteFile(numeric, []byte("token: 123456:abc\nchatID: -1005819762113\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load(numeric)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ChatID != "-1005819762113" {
		t.Fatalf("chatID %q", cfg.ChatID)
	}
	if strings.Contains(logs.String(), "123456:abc") {
		t.Fatalf("token leaked into logs: %s", logs.String())
	}
	if !strings.Contains(logs.String(), "telegram config accepted") {
		t.Fatalf("log %s", logs.String())
	}
}

func TestLoadRejectsPersonalChatID(t *testing.T) {
	logs := captureLogs(t)
	path := filepath.Join(t.TempDir(), "telegram.yaml")
	if err := os.WriteFile(path, []byte("token: \"123456:abc\"\nchatID: \"9003477934\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(logs.String(), "telegram chatID is not a channel") {
		t.Fatalf("log %s", logs.String())
	}
}

func TestSendPostsOneMessage(t *testing.T) {
	logs := captureLogs(t)
	const token = "123456:abc"
	var gotMethod, gotType, gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotType = r.Header.Get("Content-Type")
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true,"result":{"message_id":1}}`)
	}))
	defer srv.Close()

	bot, err := New(Config{Token: token, ChatID: "-1005819762113"}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	bot.root = srv.URL
	if err := bot.Send(context.Background(), "Semih Sokak"); err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method %s", gotMethod)
	}
	if gotType != "application/x-www-form-urlencoded" {
		t.Fatalf("content-type %s", gotType)
	}
	if gotPath != "/bot"+token+"/sendMessage" {
		t.Fatalf("path %s", gotPath)
	}
	if gotBody != "chat_id=-1005819762113&text=Semih+Sokak" {
		t.Fatalf("body %s", gotBody)
	}
	if !strings.Contains(logs.String(), "telegram message accepted") {
		t.Fatalf("log %s", logs.String())
	}
	if strings.Contains(logs.String(), token) {
		t.Fatalf("token leaked into logs: %s", logs.String())
	}
}

func TestSendReportsAPIRejection(t *testing.T) {
	logs := captureLogs(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"ok":false,"error_code":400,"description":"chat not found"}`)
	}))
	defer srv.Close()

	bot, err := New(Config{Token: "123456:abc", ChatID: "-1005819762113"}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	bot.root = srv.URL
	err = bot.Send(context.Background(), "Semih Sokak")
	if err == nil || !strings.Contains(err.Error(), "chat not found") {
		t.Fatalf("err %v", err)
	}
	if !strings.Contains(logs.String(), "telegram api rejected the message") {
		t.Fatalf("log %s", logs.String())
	}
}

func TestStartedSendsTheAcknowledgement(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer srv.Close()

	bot, err := New(Config{Token: "123456:abc", ChatID: "-1005819762113"}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	bot.root = srv.URL
	if err := bot.Started(context.Background()); err != nil {
		t.Fatal(err)
	}
	values, err := url.ParseQuery(gotBody)
	if err != nil {
		t.Fatal(err)
	}
	if values.Get("text") != StartedMessage {
		t.Fatalf("text %q", values.Get("text"))
	}
}

func TestSendRejectsEmptyText(t *testing.T) {
	logs := captureLogs(t)
	bot, err := New(Config{Token: "123456:abc", ChatID: "-1005819762113"}, http.DefaultClient)
	if err != nil {
		t.Fatal(err)
	}
	if err := bot.Send(context.Background(), "  "); err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(logs.String(), "telegram text is empty") {
		t.Fatalf("log %s", logs.String())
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
