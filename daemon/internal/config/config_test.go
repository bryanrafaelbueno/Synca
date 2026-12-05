package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveWritesValidConfigWithoutLeavingTempFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	cfg := &Config{
		WSAddr:      "localhost:7373",
		WatchPaths:  []string{},
		TokenFile:   filepath.Join(dir, "token.json"),
		CredFile:    filepath.Join(dir, "credentials.json"),
		ConflictDir: filepath.Join(dir, "conflicts"),
		LogLevel:    "info",
		configPath:  path,
	}

	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	var got Config
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("saved config is not valid JSON: %v", err)
	}
	if got.WSAddr != "localhost:7373" {
		t.Fatalf("WSAddr = %q, want localhost:7373", got.WSAddr)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir() error: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "config.json" {
		t.Fatalf("directory contains unexpected files: %v", entryNames(entries))
	}
}

func TestLoadRejectsUnknownSyncMode(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AppData", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)

	cfgDir := filepath.Join(dir, "synca")
	if err := os.MkdirAll(cfgDir, 0700); err != nil {
		t.Fatalf("MkdirAll() error: %v", err)
	}
	path := filepath.Join(cfgDir, "config.json")
	data := []byte(`{"ws_addr":"localhost:7373","watch_paths":[],"watch_path_modes":{"/tmp/docs":"delete_everything"}}`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatalf("WriteFile() error: %v", err)
	}

	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted an unknown sync mode; it must fail closed")
	}
}

func entryNames(entries []os.DirEntry) []string {
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}
