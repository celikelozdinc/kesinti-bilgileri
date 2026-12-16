package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/celikelozdinc/kesinti-bilgileri/internal/config"
	"github.com/celikelozdinc/kesinti-bilgileri/internal/state"
)

func TestPollSendsAKeptOutageOnce(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, plannedBody("106327", "ÇINARLI SK., SEMİH SK.", "13:00"))
	}))
	defer srv.Close()

	cfg, store := testRig(t, srv.URL)
	send := &fakeSend{}
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	if err := poll(context.Background(), cfg, store, send, srv.Client(), now); err != nil {
		t.Fatal(err)
	}
	if len(send.texts) != 1 {
		t.Fatalf("texts %#v", send.texts)
	}
	text := send.texts[0]
	for _, part := range []string{"Planlı elektrik kesintisi", "DERİNCE MERSINCIK", "SEMİH SK.", "16.12.2026 11:00–13:00", "Kod: 106327"} {
		if !strings.Contains(text, part) {
			t.Fatalf("missing %q in %q", part, text)
		}
	}

	if err := poll(context.Background(), cfg, store, send, srv.Client(), now); err != nil {
		t.Fatal(err)
	}
	if len(send.texts) != 1 {
		t.Fatalf("resent %#v", send.texts)
	}
}

func TestPollRetriesWhenSendFails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, plannedBody("106327", "SEMİH SK.", "13:00"))
	}))
	defer srv.Close()

	cfg, store := testRig(t, srv.URL)
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	failing := &fakeSend{err: errors.New("telegram down")}
	if err := poll(context.Background(), cfg, store, failing, srv.Client(), now); err == nil {
		t.Fatal("expected error")
	}
	outcome, err := store.Compare("106327", "16.12.2026|11:00|13:00|semih")
	if err != nil {
		t.Fatal(err)
	}
	if outcome != state.OutcomeNew {
		t.Fatalf("outcome %s", outcome)
	}

	working := &fakeSend{}
	if err := poll(context.Background(), cfg, store, working, srv.Client(), now); err != nil {
		t.Fatal(err)
	}
	if len(working.texts) != 1 {
		t.Fatalf("texts %#v", working.texts)
	}
}

func TestPollSendsAgainWhenTheTimeChanges(t *testing.T) {
	end := "13:00"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, plannedBody("106327", "SEMİH SK.", end))
	}))
	defer srv.Close()

	cfg, store := testRig(t, srv.URL)
	send := &fakeSend{}
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	if err := poll(context.Background(), cfg, store, send, srv.Client(), now); err != nil {
		t.Fatal(err)
	}
	end = "15:00"
	if err := poll(context.Background(), cfg, store, send, srv.Client(), now); err != nil {
		t.Fatal(err)
	}
	if len(send.texts) != 2 {
		t.Fatalf("texts %#v", send.texts)
	}
	if !strings.Contains(send.texts[1], "11:00–15:00") {
		t.Fatalf("text %q", send.texts[1])
	}
}

type fakeSend struct {
	err   error
	texts []string
}

func (f *fakeSend) Send(_ context.Context, text string) error {
	f.texts = append(f.texts, text)
	return f.err
}

func testRig(t *testing.T, endpoint string) (config.Config, *state.File) {
	t.Helper()
	cfg := config.Config{
		Kind:     "electricity",
		Endpoint: endpoint,
		City:     "KOCAELİ",
		Districts: []config.District{{
			Name: "DERİNCE",
			Neighbourhoods: []config.Neighbourhood{{
				Name:    "MERSINCIK",
				Streets: []string{"Semih"},
			}},
		}},
		LookaheadDays: 14,
		Interval:      time.Hour,
		StateFile:     filepath.Join(t.TempDir(), "state", "electricity.json"),
	}
	store, err := state.Open(cfg.StateFile)
	if err != nil {
		t.Fatal(err)
	}
	return cfg, store
}

func plannedBody(code, streets, end string) string {
	return fmt.Sprintf(`{"Data":[{"ZPKNO":"%s","ZIL":"KOCAELİ","ZILCE":"DERİNCE","ZMAHALLE":"MERSINCIK","ZCSBM":"%s","ZPLANTAR":"16.12.2026","ZBASSAAT":"11:00","ZBITSAAT":"%s"}],"Total":1,"Errors":null}`, code, streets, end)
}
