package state

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Outcome is the relation between a key and the fingerprint already on disk.
type Outcome string

const (
	OutcomeNew       Outcome = "new"
	OutcomeUnchanged Outcome = "unchanged"
	OutcomeChanged   Outcome = "changed"
)

// Entry is one announced outage. The caller chooses the key and the fingerprint.
type Entry struct {
	Fingerprint string    `json:"fingerprint"`
	NotifiedAt  time.Time `json:"notifiedAt"`
}

// File is the JSON store named by a config file.
type File struct {
	path  string
	items map[string]Entry
}

// Open reads the store. A missing file is an empty store.
func Open(path string) (*File, error) {
	slog.Info("opening state", "path", path)
	path = strings.TrimSpace(path)
	if path == "" {
		slog.Error("state path is empty")
		return nil, fmt.Errorf("state path is required")
	}
	slog.Info("state path is set", "path", path)

	body, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			slog.Info("state file is missing", "path", path)
			return &File{path: path, items: map[string]Entry{}}, nil
		}
		slog.Error("state file read failed", "path", path, "err", err)
		return nil, err
	}
	slog.Info("state file read", "path", path, "bytes", len(body))

	if len(strings.TrimSpace(string(body))) == 0 {
		slog.Info("state file is empty", "path", path)
		return &File{path: path, items: map[string]Entry{}}, nil
	}
	slog.Info("state file has content", "path", path)

	var items map[string]Entry
	if err := json.Unmarshal(body, &items); err != nil {
		slog.Error("state json unmarshal failed", "path", path, "err", err)
		return nil, err
	}
	slog.Info("state json unmarshaled", "path", path, "keys", len(items))
	if items == nil {
		slog.Info("state json is null", "path", path)
		items = map[string]Entry{}
	} else {
		slog.Info("state json has a map", "path", path, "keys", len(items))
	}
	return &File{path: path, items: items}, nil
}

// Compare reports whether key is new, unchanged, or carrying a different fingerprint.
func (f *File) Compare(key, fingerprint string) (Outcome, error) {
	slog.Info("comparing state", "path", f.path, "key", key, "fingerprint", fingerprint)
	if err := require(key, fingerprint); err != nil {
		slog.Error("state comparison rejected", "path", f.path, "err", err)
		return "", err
	}
	slog.Info("state comparison values are present", "path", f.path, "key", key)

	entry, ok := f.items[key]
	if !ok {
		slog.Info("state key is new", "path", f.path, "key", key)
		return OutcomeNew, nil
	}
	slog.Info("state key is present", "path", f.path, "key", key, "storedFingerprint", entry.Fingerprint)
	if entry.Fingerprint == fingerprint {
		slog.Info("state fingerprint is unchanged", "path", f.path, "key", key, "fingerprint", fingerprint)
		return OutcomeUnchanged, nil
	}
	slog.Info("state fingerprint changed", "path", f.path, "key", key, "storedFingerprint", entry.Fingerprint, "fingerprint", fingerprint)
	return OutcomeChanged, nil
}

// Commit stores a new or changed fingerprint and writes the file.
// An unchanged fingerprint does not rewrite the file.
func (f *File) Commit(key, fingerprint string) error {
	outcome, err := f.Compare(key, fingerprint)
	if err != nil {
		slog.Error("state commit rejected", "path", f.path, "key", key, "err", err)
		return err
	}
	slog.Info("state commit outcome", "path", f.path, "key", key, "outcome", outcome)
	if outcome == OutcomeUnchanged {
		slog.Info("state file not rewritten", "path", f.path, "key", key)
		return nil
	}
	slog.Info("state entry will be written", "path", f.path, "key", key, "outcome", outcome)

	if err := f.ensureDir(); err != nil {
		slog.Error("state directory rejected", "path", f.path, "err", err)
		return err
	}
	slog.Info("state directory is usable", "path", f.path)

	updated := copyItems(f.items)
	updated[key] = Entry{Fingerprint: fingerprint, NotifiedAt: time.Now()}
	body, err := json.MarshalIndent(updated, "", "  ")
	if err != nil {
		slog.Error("state json marshal failed", "path", f.path, "err", err)
		return err
	}
	slog.Info("state json marshaled", "path", f.path, "bytes", len(body))

	tmp := f.path + ".tmp"
	if err := os.WriteFile(tmp, body, 0o600); err != nil {
		slog.Error("state temp file write failed", "path", tmp, "err", err)
		return err
	}

	slog.Info("state temp file written", "path", tmp, "bytes", len(body))
	// swap is atomic: a reader always sees either the complete old file or the complete new file.
	if err := os.Rename(tmp, f.path); err != nil {
		slog.Error("state temp file rename failed", "from", tmp, "to", f.path, "err", err)
		return err
	}
	slog.Info("state file renamed", "from", tmp, "to", f.path)
	f.items = updated
	slog.Info("state committed", "path", f.path, "key", key, "fingerprint", fingerprint, "keys", len(f.items))
	return nil
}

func require(key, fingerprint string) error {
	if strings.TrimSpace(key) == "" {
		slog.Error("state key is empty")
		return fmt.Errorf("state key is required")
	}
	slog.Info("state key is set", "key", key)
	if strings.TrimSpace(fingerprint) == "" {
		slog.Error("state fingerprint is empty", "key", key)
		return fmt.Errorf("state fingerprint is required")
	}
	slog.Info("state fingerprint is set", "key", key)
	return nil
}

func (f *File) ensureDir() error {
	dir := filepath.Dir(f.path)
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			slog.Info("state directory is missing", "dir", dir)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				slog.Error("state directory create failed", "dir", dir, "err", err)
				return err
			}
			slog.Info("state directory created", "dir", dir)
			return nil
		}
		slog.Error("state directory stat failed", "dir", dir, "err", err)
		return err
	}
	slog.Info("state directory stat succeeded", "dir", dir)
	if !info.IsDir() {
		slog.Error("state directory path is not a directory", "dir", dir)
		return fmt.Errorf("state directory %s is not a directory", dir)
	}
	slog.Info("state directory is present", "dir", dir)
	return nil
}

func copyItems(items map[string]Entry) map[string]Entry {
	copied := make(map[string]Entry, len(items)+1)
	for key, entry := range items {
		copied[key] = entry
	}
	return copied
}
