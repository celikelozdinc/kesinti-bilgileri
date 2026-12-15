package state

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenMissingFile(t *testing.T) {
	logs := captureLogs(t)
	path := filepath.Join(t.TempDir(), "state", "electricity.json")
	file, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	outcome, err := file.Compare("106327", "09.12.2026|11:00|13:00|semih")
	if err != nil {
		t.Fatal(err)
	}
	if outcome != OutcomeNew {
		t.Fatalf("outcome %s", outcome)
	}
	if !strings.Contains(logs.String(), "state file is missing") {
		t.Fatalf("log %s", logs.String())
	}
}

func TestCommitWritesAndSkipsUnchanged(t *testing.T) {
	logs := captureLogs(t)
	path := filepath.Join(t.TempDir(), "state", "electricity.json")
	file, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	fingerprint := "09.12.2026|11:00|13:00|semih"
	if err := file.Commit("106327", fingerprint); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	outcome, err := reopened.Compare("106327", fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	if outcome != OutcomeUnchanged {
		t.Fatalf("outcome %s", outcome)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := reopened.Commit("106327", fingerprint); err != nil {
		t.Fatal(err)
	}
	again, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !again.ModTime().Equal(info.ModTime()) {
		t.Fatalf("unchanged commit rewrote the file")
	}
	if !strings.Contains(logs.String(), "state file not rewritten") {
		t.Fatalf("log %s", logs.String())
	}
}

func TestCommitReplacesChangedFingerprint(t *testing.T) {
	logs := captureLogs(t)
	path := filepath.Join(t.TempDir(), "electricity.json")
	file, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Commit("106327", "09.12.2026|11:00|13:00|semih"); err != nil {
		t.Fatal(err)
	}
	if err := file.Commit("106327", "09.12.2026|13:00|15:00|semih"); err != nil {
		t.Fatal(err)
	}
	outcome, err := file.Compare("106327", "09.12.2026|13:00|15:00|semih")
	if err != nil {
		t.Fatal(err)
	}
	if outcome != OutcomeUnchanged {
		t.Fatalf("outcome %s", outcome)
	}
	if !strings.Contains(logs.String(), "state fingerprint changed") {
		t.Fatalf("log %s", logs.String())
	}
}

func TestOpenRejectsBadJSON(t *testing.T) {
	logs := captureLogs(t)
	path := filepath.Join(t.TempDir(), "electricity.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Open(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(logs.String(), "state json unmarshal failed") {
		t.Fatalf("log %s", logs.String())
	}
}

func TestCompareRejectsEmptyKey(t *testing.T) {
	logs := captureLogs(t)
	file, err := Open(filepath.Join(t.TempDir(), "electricity.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = file.Compare(" ", "fingerprint")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(logs.String(), "state key is empty") {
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
