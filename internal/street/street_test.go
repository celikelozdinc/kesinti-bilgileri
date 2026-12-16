package street

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestKeyFoldsTurkishLetters(t *testing.T) {
	captureLogs(t)
	key := Key("İ")
	if key != "i" || key != Key("I") || key != Key("ı") || key != Key("i") {
		t.Fatalf("dotted and dotless i folded to %q", key)
	}
	if Key("ŞĞÜÖÇ") != "sguoc" {
		t.Fatalf("folded %q", Key("ŞĞÜÖÇ"))
	}
}

func TestSemihMatchesSiteSpelling(t *testing.T) {
	logs := captureLogs(t)
	if Key("Semih") != Key("SEMİH SK.") || Key("Semih") != Key("Semih Sokak") {
		t.Fatalf("keys %q %q %q", Key("Semih"), Key("SEMİH SK."), Key("Semih Sokak"))
	}
	if !Same("Semih", "SEMİH SK.") {
		t.Fatal("expected the same street")
	}
	if !strings.Contains(logs.String(), "streets match") {
		t.Fatalf("log %s", logs.String())
	}
}

func TestShortNameDoesNotMatchLongerName(t *testing.T) {
	logs := captureLogs(t)
	if Same("ATA", "ATACAN") {
		t.Fatal("ATA matched ATACAN")
	}
	if !strings.Contains(logs.String(), "streets differ") {
		t.Fatalf("log %s", logs.String())
	}
}

func TestCaddeSuffix(t *testing.T) {
	captureLogs(t)
	if !Same("Bağdat Cadde", "BAĞDAT CD.") {
		t.Fatal("expected the same street")
	}
}

func TestMatchFindsOneConfiguredStreet(t *testing.T) {
	logs := captureLogs(t)
	part, ok := Match("ÇINARLI SK., SEMİH SK.", []string{"Semih"})
	if !ok || part != "SEMİH SK." {
		t.Fatalf("match %q %v", part, ok)
	}
	part, ok = Match("ÇINARLI SK.", []string{"Semih"})
	if ok || part != "" {
		t.Fatalf("unexpected match %q %v", part, ok)
	}
	if !strings.Contains(logs.String(), "configured street matched") || !strings.Contains(logs.String(), "row has no configured street") {
		t.Fatalf("log %s", logs.String())
	}
}

func TestEmptyName(t *testing.T) {
	logs := captureLogs(t)
	if Same("  ", "Semih") {
		t.Fatal("blank name matched")
	}
	if !strings.Contains(logs.String(), "street comparison has an empty key") {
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
