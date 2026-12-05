package drive

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func md5Hex(data []byte) string {
	sum := md5.Sum(data)
	return hex.EncodeToString(sum[:])
}

func TestWriteDownloadReplacesDestinationAfterVerification(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(dest, []byte("old"), 0644); err != nil {
		t.Fatalf("setup WriteFile() error: %v", err)
	}

	content := []byte("new content")
	if err := writeDownload(dest, bytes.NewReader(content), md5Hex(content), int64(len(content))); err != nil {
		t.Fatalf("writeDownload() error: %v", err)
	}

	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("content = %q, want %q", got, content)
	}
	assertOnlyFile(t, dir, "notes.txt")
}

func TestWriteDownloadKeepsOldFileOnChecksumMismatch(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(dest, []byte("old"), 0644); err != nil {
		t.Fatalf("setup WriteFile() error: %v", err)
	}

	content := []byte("new content")
	err := writeDownload(dest, bytes.NewReader(content), md5Hex([]byte("different")), int64(len(content)))
	if err == nil {
		t.Fatal("writeDownload() accepted a checksum mismatch")
	}

	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if string(got) != "old" {
		t.Fatalf("destination changed despite failed verification: %q", got)
	}
	assertOnlyFile(t, dir, "notes.txt")
}

func TestWriteDownloadKeepsOldFileOnShortRead(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(dest, []byte("old"), 0644); err != nil {
		t.Fatalf("setup WriteFile() error: %v", err)
	}

	content := []byte("short")
	err := writeDownload(dest, bytes.NewReader(content), md5Hex(content), int64(len(content)+1))
	if err == nil {
		t.Fatal("writeDownload() accepted a size mismatch")
	}

	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if string(got) != "old" {
		t.Fatalf("destination changed despite failed size check: %q", got)
	}
	assertOnlyFile(t, dir, "notes.txt")
}

func TestWriteDownloadCleansUpOnReadError(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(dest, []byte("old"), 0644); err != nil {
		t.Fatalf("setup WriteFile() error: %v", err)
	}

	r := &failingReader{data: []byte("partial"), err: errors.New("connection reset")}
	if err := writeDownload(dest, r, "", 0); err == nil {
		t.Fatal("writeDownload() accepted a read error")
	}

	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if string(got) != "old" {
		t.Fatalf("destination changed despite read error: %q", got)
	}
	assertOnlyFile(t, dir, "notes.txt")
}

func TestWriteDownloadWithoutChecksumStillReplacesDestination(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "notes.txt")
	content := []byte("content")
	if err := writeDownload(dest, bytes.NewReader(content), "", 0); err != nil {
		t.Fatalf("writeDownload() error: %v", err)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("content = %q, want %q", got, content)
	}
}

type failingReader struct {
	data []byte
	err  error
	read bool
}

func (r *failingReader) Read(p []byte) (int, error) {
	if !r.read {
		r.read = true
		n := copy(p, r.data)
		return n, nil
	}
	return 0, r.err
}

func assertOnlyFile(t *testing.T, dir, want string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir() error: %v", err)
	}
	for _, entry := range entries {
		if entry.Name() != want {
			t.Fatalf("unexpected file left behind: %s", entry.Name())
		}
		if strings.Contains(entry.Name(), ".part-") {
			t.Fatalf("partial download left behind: %s", entry.Name())
		}
	}
	if len(entries) != 1 {
		t.Fatalf("directory contains %d entries, want 1", len(entries))
	}
}

var _ io.Reader = (*failingReader)(nil)
