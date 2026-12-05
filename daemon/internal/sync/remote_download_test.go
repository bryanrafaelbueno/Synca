package sync

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/synca/daemon/internal/config"
	"github.com/synca/daemon/internal/drive"
)

const folderMime = "application/vnd.google-apps.folder"

type fakeRemote struct {
	tree     map[string][]*drive.File
	contents map[string][]byte
	listErr  map[string]error
}

func (f *fakeRemote) ListFiles(_ context.Context, folderID string) ([]*drive.File, error) {
	if err := f.listErr[folderID]; err != nil {
		return nil, err
	}
	return f.tree[folderID], nil
}

func (f *fakeRemote) DownloadFileVerified(_ context.Context, fileID, destPath, _ string, _ int64) error {
	data, ok := f.contents[fileID]
	if !ok {
		return fmt.Errorf("no fake content for %s", fileID)
	}
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return err
	}
	return os.WriteFile(destPath, data, 0644)
}

func remoteFile(id, name, mime, content string) *drive.File {
	file := &drive.File{ID: id, Name: name, MimeType: mime}
	if content != "" {
		file.Size = int64(len(content))
	}
	return file
}

func remoteFolder(id, name string) *drive.File {
	return &drive.File{ID: id, Name: name, MimeType: folderMime}
}

func newTestEngine(root string, ignored []string) *Engine {
	return &Engine{
		cfg: &config.Config{
			WatchPaths:     []string{root},
			IgnoredFolders: ignored,
		},
		files: make(map[string]*FileEntry),
	}
}

func TestDownloadRemoteTreeDownloadsNestedFiles(t *testing.T) {
	root := t.TempDir()
	remote := &fakeRemote{
		tree: map[string][]*drive.File{
			"root": {remoteFile("a", "a.txt", "text/plain", "A"), remoteFolder("sub", "sub")},
			"sub":  {remoteFile("b", "b.txt", "text/plain", "B"), remoteFolder("deep", "deep")},
			"deep": {remoteFile("c", "c.txt", "text/plain", "C")},
		},
		contents: map[string][]byte{"a": []byte("A"), "b": []byte("B"), "c": []byte("C")},
	}
	engine := newTestEngine(root, nil)
	remotePaths := make(map[string]bool)

	complete := engine.downloadRemoteTree(context.Background(), remote, root, root, "root", make(map[string]struct{}), 0, 100, remotePaths)
	if !complete {
		t.Fatal("downloadRemoteTree reported an incomplete traversal")
	}

	for name, want := range map[string]string{
		"a.txt":          "A",
		"sub/b.txt":      "B",
		"sub/deep/c.txt": "C",
	} {
		path := filepath.Join(root, name)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("expected %s to be downloaded: %v", name, err)
		}
		if string(data) != want {
			t.Fatalf("%s content = %q, want %q", name, data, want)
		}
		if entry := engine.files[path]; entry == nil || entry.Status != StatusSynced {
			t.Fatalf("%s status was not recorded as synced", name)
		}
		if !remotePaths[path] {
			t.Fatalf("%s missing from remote path set", name)
		}
	}
}

func TestDownloadRemoteTreeSkipsIgnoredFolder(t *testing.T) {
	root := t.TempDir()
	remote := &fakeRemote{
		tree: map[string][]*drive.File{
			"root": {remoteFolder("nm", "node_modules"), remoteFolder("src", "src")},
			"nm":   {remoteFile("js", "index.js", "text/javascript", "ignored")},
			"src":  {remoteFile("app", "app.js", "text/javascript", "kept")},
		},
		contents: map[string][]byte{"js": []byte("ignored"), "app": []byte("kept")},
	}
	engine := newTestEngine(root, []string{"node_modules"})

	complete := engine.downloadRemoteTree(context.Background(), remote, root, root, "root", make(map[string]struct{}), 0, 100, make(map[string]bool))
	if !complete {
		t.Fatal("downloadRemoteTree reported an incomplete traversal")
	}

	if _, err := os.Stat(filepath.Join(root, "node_modules")); !os.IsNotExist(err) {
		t.Fatalf("ignored folder was created on disk (err=%v)", err)
	}
	if _, err := os.Stat(filepath.Join(root, "src", "app.js")); err != nil {
		t.Fatalf("non-ignored file was not downloaded: %v", err)
	}
}

func TestDownloadRemoteTreeRejectsUnsafeName(t *testing.T) {
	root := t.TempDir()
	remote := &fakeRemote{
		tree: map[string][]*drive.File{
			"root": {
				remoteFile("evil", "../escape.txt", "text/plain", "evil"),
				remoteFile("ok", "ok.txt", "text/plain", "ok"),
			},
		},
		contents: map[string][]byte{"evil": []byte("evil"), "ok": []byte("ok")},
	}
	engine := newTestEngine(root, nil)

	complete := engine.downloadRemoteTree(context.Background(), remote, root, root, "root", make(map[string]struct{}), 0, 100, make(map[string]bool))
	if !complete {
		t.Fatal("downloadRemoteTree reported an incomplete traversal")
	}

	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "escape.txt")); !os.IsNotExist(err) {
		t.Fatalf("unsafe remote name escaped the watch root (err=%v)", err)
	}
	if _, err := os.Stat(filepath.Join(root, "ok.txt")); err != nil {
		t.Fatalf("safe file was not downloaded: %v", err)
	}
}

func TestDownloadRemoteTreeStopsOnCycle(t *testing.T) {
	root := t.TempDir()
	remote := &fakeRemote{
		tree: map[string][]*drive.File{
			"root": {remoteFolder("loop", "loop")},
			"loop": {remoteFolder("loop", "loop"), remoteFile("inside", "inside.txt", "text/plain", "inside")},
		},
		contents: map[string][]byte{"inside": []byte("inside")},
	}
	engine := newTestEngine(root, nil)

	complete := engine.downloadRemoteTree(context.Background(), remote, root, root, "root", make(map[string]struct{}), 0, 100, make(map[string]bool))
	if !complete {
		t.Fatal("downloadRemoteTree reported an incomplete traversal for a cycle")
	}
	if _, err := os.Stat(filepath.Join(root, "loop", "inside.txt")); err != nil {
		t.Fatalf("file inside a cyclic folder was not downloaded: %v", err)
	}
}

func TestDownloadRemoteTreeStopsAtMaxDepth(t *testing.T) {
	root := t.TempDir()
	remote := &fakeRemote{
		tree: map[string][]*drive.File{
			"root": {remoteFolder("d1", "d1")},
			"d1":   {remoteFolder("d2", "d2")},
			"d2":   {remoteFolder("d3", "d3")},
			"d3":   {remoteFile("f", "f.txt", "text/plain", "f")},
		},
		contents: map[string][]byte{"f": []byte("f")},
	}
	engine := newTestEngine(root, nil)

	complete := engine.downloadRemoteTree(context.Background(), remote, root, root, "root", make(map[string]struct{}), 0, 2, make(map[string]bool))
	if complete {
		t.Fatal("downloadRemoteTree reported a complete traversal despite hitting the depth limit")
	}
	if _, err := os.Stat(filepath.Join(root, "d1", "d2", "d3")); !os.IsNotExist(err) {
		t.Fatalf("folder beyond the depth limit was created (err=%v)", err)
	}
}

func TestDownloadRemoteTreeReportsIncompleteTreeOnListError(t *testing.T) {
	root := t.TempDir()
	remote := &fakeRemote{
		tree: map[string][]*drive.File{
			"root": {remoteFolder("sub", "sub")},
		},
		listErr: map[string]error{"sub": errors.New("temporary Drive failure")},
	}
	engine := newTestEngine(root, nil)

	complete := engine.downloadRemoteTree(context.Background(), remote, root, root, "root", make(map[string]struct{}), 0, 100, make(map[string]bool))
	if complete {
		t.Fatal("downloadRemoteTree reported a complete traversal after a folder listing failed")
	}
	entry := engine.files[filepath.Join(root, "sub")]
	if entry == nil || entry.Status != StatusError {
		t.Fatalf("failed remote folder was not marked as an error: %#v", entry)
	}
}

func TestDownloadRemoteTreeSkipsGoogleNativeFiles(t *testing.T) {
	root := t.TempDir()
	remote := &fakeRemote{
		tree: map[string][]*drive.File{
			"root": {
				remoteFile("doc", "Doc", "application/vnd.google-apps.document", ""),
				remoteFile("ok", "ok.txt", "text/plain", "ok"),
			},
		},
		contents: map[string][]byte{"ok": []byte("ok")},
	}
	engine := newTestEngine(root, nil)

	complete := engine.downloadRemoteTree(context.Background(), remote, root, root, "root", make(map[string]struct{}), 0, 100, make(map[string]bool))
	if !complete {
		t.Fatal("downloadRemoteTree reported an incomplete traversal")
	}
	if _, err := os.Stat(filepath.Join(root, "Doc")); !os.IsNotExist(err) {
		t.Fatalf("Google-native document was written as a regular file (err=%v)", err)
	}
	if _, err := os.Stat(filepath.Join(root, "ok.txt")); err != nil {
		t.Fatalf("regular file was not downloaded: %v", err)
	}
}
