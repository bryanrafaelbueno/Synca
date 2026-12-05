package conflicts

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestKeepBothCreatesUniqueCopiesWithinSameSecond(t *testing.T) {
	dir := t.TempDir()
	conflictDir := filepath.Join(dir, "conflicts")
	src := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(src, []byte("local version"), 0644); err != nil {
		t.Fatalf("setup WriteFile() error: %v", err)
	}

	detector := NewDetector(conflictDir, StrategyKeepBoth)
	fixed := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	detector.now = func() time.Time { return fixed }

	conflict := &Conflict{LocalPath: src, RemoteName: "notes.txt"}
	first, _, err := detector.Resolve(conflict)
	if err != nil {
		t.Fatalf("first Resolve() error: %v", err)
	}
	second, _, err := detector.Resolve(conflict)
	if err != nil {
		t.Fatalf("second Resolve() error: %v", err)
	}

	if first == second {
		t.Fatalf("both conflicts resolved to the same path %q; one copy would be overwritten", first)
	}
	for _, path := range []string{first, second} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("conflict copy %s missing: %v", path, err)
		}
		if string(data) != "local version" {
			t.Fatalf("conflict copy %s has content %q", path, data)
		}
	}

	entries, err := os.ReadDir(conflictDir)
	if err != nil {
		t.Fatalf("ReadDir() error: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("conflict backup directory has %d files, want 2", len(entries))
	}

	if _, err := os.Stat(src); err != nil {
		t.Fatalf("original file was removed: %v", err)
	}
}
