package sedas

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchReadsEveryPage(t *testing.T) {
	logs := captureLogs(t)
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(body))
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(string(body), "page=2") {
			_, _ = io.WriteString(w, `{"Data":[{"ZPKNO":"106330","ZIL":"KOCAELİ","ZILCE":"DERİNCE","ZMAHALLE":"ŞİRİNTEPE","ZCSBM":"SEMİH SK.","ZPLANTAR":"09.12.2026","ZBASSAAT":"13:00","ZBITSAAT":"15:00"}],"Total":101,"Errors":null}`)
			return
		}
		_, _ = io.WriteString(w, fullPage())
	}))
	defer srv.Close()

	rows, err := Fetch(context.Background(), srv.Client(), Query{
		Endpoint:      srv.URL,
		City:          "KOCAELİ",
		District:      "DERİNCE",
		Neighbourhood: "MERSINCIK",
		From:          time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC),
		To:            time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != pageSize+1 {
		t.Fatalf("rows %d", len(rows))
	}
	first := rows[0]
	if first.Code != "106327" || first.City != "KOCAELİ" || first.District != "DERİNCE" || first.Streets != "SEMIH, SEMİH SK." {
		t.Fatalf("first %#v", first)
	}
	if first.Date != "09.12.2026" || first.Start != "11:00" || first.End != "13:00" {
		t.Fatalf("when %#v", first)
	}
	if rows[len(rows)-1].Code != "106330" {
		t.Fatalf("last %#v", rows[len(rows)-1])
	}
	joined := strings.Join(bodies, "\n")
	for _, part := range []string{"City=KOCAEL%C4%B0", "District=DER%C4%B0NCE", "Quarter=MERSINCIK", "StartDate=2026-12-09", "EndDate=2026-12-23", "page=1", "page=2"} {
		if !strings.Contains(joined, part) {
			t.Fatalf("request missing %s\n%s", part, joined)
		}
	}
	if !strings.Contains(logs.String(), "sedas has another page") {
		t.Fatalf("log %s", logs.String())
	}
}

func fullPage() string {
	var b strings.Builder
	b.WriteString(`{"Data":[`)
	for i := 0; i < pageSize; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		if i == 0 {
			b.WriteString(`{"ZPKNO":"106327","ZIL":"KOCAELİ","ZILCE":"DERİNCE","ZMAHALLE":"ŞİRİNTEPE","ZCSBM":"SEMIH, SEMİH SK.","ZPLANTAR":"09.12.2026","ZBASSAAT":"11:00","ZBITSAAT":"13:00"}`)
			continue
		}
		b.WriteString(`{"ZPKNO":"x","ZIL":"KOCAELİ","ZILCE":"DERİNCE","ZMAHALLE":"ŞİRİNTEPE","ZCSBM":"SEMİH SK.","ZPLANTAR":"09.12.2026","ZBASSAAT":"11:00","ZBITSAAT":"13:00"}`)
	}
	b.WriteString(`],"Total":101,"Errors":null}`)
	return b.String()
}

func TestFetchStopsWhenThePageIsShort(t *testing.T) {
	captureLogs(t)
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"Data":[{"ZPKNO":"1","ZIL":"KOCAELİ","ZILCE":"DERİNCE","ZMAHALLE":"","ZCSBM":"SEMİH SK.","ZPLANTAR":"09.12.2026","ZBASSAAT":"11:00","ZBITSAAT":"13:00"}],"Total":1,"Errors":null}`)
	}))
	defer srv.Close()

	rows, err := Fetch(context.Background(), srv.Client(), Query{
		Endpoint:      srv.URL,
		City:          "KOCAELİ",
		District:      "DERİNCE",
		Neighbourhood: "MERSINCIK",
		From:          time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC),
		To:            time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || calls != 1 {
		t.Fatalf("rows %d calls %d", len(rows), calls)
	}
}

func TestFetchRejectsHTTPError(t *testing.T) {
	logs := captureLogs(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusBadGateway)
	}))
	defer srv.Close()

	_, err := Fetch(context.Background(), srv.Client(), Query{
		Endpoint:      srv.URL,
		City:          "KOCAELİ",
		District:      "DERİNCE",
		Neighbourhood: "MERSINCIK",
		From:          time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC),
		To:            time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC),
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(logs.String(), "sedas status is not OK") {
		t.Fatalf("log %s", logs.String())
	}
}

func TestFetchRejectsPageError(t *testing.T) {
	logs := captureLogs(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"Data":null,"Total":0,"Errors":"failed"}`)
	}))
	defer srv.Close()

	_, err := Fetch(context.Background(), srv.Client(), Query{
		Endpoint:      srv.URL,
		City:          "KOCAELİ",
		District:      "DERİNCE",
		Neighbourhood: "MERSINCIK",
		From:          time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC),
		To:            time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC),
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(logs.String(), "sedas page returned an error") {
		t.Fatalf("log %s", logs.String())
	}
}

func TestFetchRejectsMissingDistrict(t *testing.T) {
	logs := captureLogs(t)
	_, err := Fetch(context.Background(), http.DefaultClient, Query{
		Endpoint: "https://www.sedas.com/Home/PostPlannedListAll",
		City:     "KOCAELİ",
		From:     time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC),
		To:       time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC),
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(logs.String(), "sedas district is empty") {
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
