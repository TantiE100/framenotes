package filesystem

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"framenotes/api/internal/domain/ports"
)

var _ ports.MediaStore = (*Store)(nil)

type failingReader struct {
	delivered bool
}

func (r *failingReader) Read(buffer []byte) (int, error) {
	if r.delivered {
		return 0, errors.New("connection reset")
	}
	r.delivered = true
	return copy(buffer, "partial"), nil
}

func newStore(t *testing.T) (*Store, string) {
	t.Helper()
	root := t.TempDir()
	return NewStore(root), root
}

func TestPaths(t *testing.T) {
	store, root := newStore(t)
	cases := map[string]string{
		store.SourcePath(7):      filepath.Join(root, "versions", "7", "source"),
		store.VideoPath(7):       filepath.Join(root, "versions", "7", "video.mp4"),
		store.PosterPath(7):      filepath.Join(root, "versions", "7", "poster.jpg"),
		store.AudioPath(7):       filepath.Join(root, "versions", "7", "audio.wav"),
		store.FramePath(7, 4500): filepath.Join(root, "versions", "7", "frames", "4500.jpg"),
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}

func TestSaveSourceWritesContentAndPermissions(t *testing.T) {
	store, _ := newStore(t)
	content := bytes.Repeat([]byte("frame"), 1000)

	if err := store.SaveSource(context.Background(), 3, bytes.NewReader(content)); err != nil {
		t.Fatalf("save: %v", err)
	}

	got, err := os.ReadFile(store.SourcePath(3))
	if err != nil || !bytes.Equal(got, content) {
		t.Fatalf("content mismatch, err=%v", err)
	}
	info, err := os.Stat(store.SourcePath(3))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != fileMode {
		t.Errorf("file mode %v, want %v", info.Mode().Perm(), os.FileMode(fileMode))
	}
}

func TestSaveSourceReplacesExistingFile(t *testing.T) {
	store, _ := newStore(t)
	ctx := context.Background()
	if err := store.SaveSource(ctx, 1, strings.NewReader("first")); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveSource(ctx, 1, strings.NewReader("second")); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(store.SourcePath(1))
	if string(got) != "second" {
		t.Errorf("got %q", got)
	}
}

func TestSaveSourceFailureLeavesNoPartialFile(t *testing.T) {
	store, _ := newStore(t)

	err := store.SaveSource(context.Background(), 5, &failingReader{})
	if err == nil {
		t.Fatal("expected an error")
	}

	entries, readErr := os.ReadDir(filepath.Dir(store.SourcePath(5)))
	if readErr != nil {
		t.Fatal(readErr)
	}
	if len(entries) != 0 {
		t.Errorf("expected an empty directory, found %d entries", len(entries))
	}
}

func TestSaveSourceFailureKeepsPreviousFile(t *testing.T) {
	store, _ := newStore(t)
	ctx := context.Background()
	if err := store.SaveSource(ctx, 5, strings.NewReader("original")); err != nil {
		t.Fatal(err)
	}

	if err := store.SaveSource(ctx, 5, &failingReader{}); err == nil {
		t.Fatal("expected an error")
	}

	got, _ := os.ReadFile(store.SourcePath(5))
	if string(got) != "original" {
		t.Errorf("got %q", got)
	}
}

func TestSaveSourceStopsOnCanceledContext(t *testing.T) {
	store, _ := newStore(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := store.SaveSource(ctx, 2, strings.NewReader("data"))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
	if ok, _ := store.Exists(context.Background(), store.SourcePath(2)); ok {
		t.Error("source must not exist")
	}
}

func TestSaveSourceFailsWhenRootIsAFile(t *testing.T) {
	root := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(root, []byte("x"), fileMode); err != nil {
		t.Fatal(err)
	}
	store := NewStore(root)

	if err := store.SaveSource(context.Background(), 1, strings.NewReader("data")); err == nil {
		t.Fatal("expected an error")
	}
}

func TestReadAndExists(t *testing.T) {
	store, _ := newStore(t)
	ctx := context.Background()
	path := store.PosterPath(9)

	ok, err := store.Exists(ctx, path)
	if err != nil || ok {
		t.Fatalf("missing file: ok=%v err=%v", ok, err)
	}
	if _, err := store.Read(ctx, path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("read missing: %v", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), directoryMode); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("jpeg"), fileMode); err != nil {
		t.Fatal(err)
	}

	ok, err = store.Exists(ctx, path)
	if err != nil || !ok {
		t.Fatalf("existing file: ok=%v err=%v", ok, err)
	}
	got, err := store.Read(ctx, path)
	if err != nil || string(got) != "jpeg" {
		t.Fatalf("read: %q %v", got, err)
	}
}

func TestExistsIsFalseForDirectories(t *testing.T) {
	store, _ := newStore(t)
	if err := os.MkdirAll(filepath.Dir(store.FramePath(1, 0)), directoryMode); err != nil {
		t.Fatal(err)
	}

	ok, err := store.Exists(context.Background(), filepath.Dir(store.FramePath(1, 0)))
	if err != nil || ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}

func TestRemoveIsIdempotent(t *testing.T) {
	store, _ := newStore(t)
	ctx := context.Background()
	if err := store.SaveSource(ctx, 4, strings.NewReader("x")); err != nil {
		t.Fatal(err)
	}

	if err := store.Remove(ctx, store.SourcePath(4)); err != nil {
		t.Fatalf("first remove: %v", err)
	}
	if err := store.Remove(ctx, store.SourcePath(4)); err != nil {
		t.Fatalf("second remove: %v", err)
	}
	if ok, _ := store.Exists(ctx, store.SourcePath(4)); ok {
		t.Error("file still exists")
	}
}

func TestRemoveReportsFailures(t *testing.T) {
	store, _ := newStore(t)
	directory := filepath.Dir(store.FramePath(1, 0))
	if err := os.MkdirAll(directory, directoryMode); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "0.jpg"), []byte("x"), fileMode); err != nil {
		t.Fatal(err)
	}

	if err := store.Remove(context.Background(), directory); err == nil {
		t.Fatal("expected an error removing a non-empty directory")
	}
}

func TestDeleteVersionRemovesEverything(t *testing.T) {
	store, root := newStore(t)
	ctx := context.Background()
	if err := store.SaveSource(ctx, 6, strings.NewReader("x")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(store.FramePath(6, 100)), directoryMode); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.FramePath(6, 100), []byte("jpeg"), fileMode); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveSource(ctx, 7, strings.NewReader("keep")); err != nil {
		t.Fatal(err)
	}

	if err := store.DeleteVersion(ctx, 6); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := store.DeleteVersion(ctx, 6); err != nil {
		t.Fatalf("delete twice: %v", err)
	}

	if _, err := os.Stat(filepath.Join(root, "versions", "6")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("version directory still exists: %v", err)
	}
	if ok, _ := store.Exists(ctx, store.SourcePath(7)); !ok {
		t.Error("another version was deleted")
	}
}

func TestOperationsRejectPathsOutsideRoot(t *testing.T) {
	store, root := newStore(t)
	ctx := context.Background()
	outside := filepath.Join(filepath.Dir(root), "outside.txt")
	traversal := filepath.Join(root, "versions", "..", "..", "outside.txt")

	for _, path := range []string{outside, traversal} {
		if _, err := store.Read(ctx, path); !errors.Is(err, ErrOutsideRoot) {
			t.Errorf("read %s: %v", path, err)
		}
		if _, err := store.Exists(ctx, path); !errors.Is(err, ErrOutsideRoot) {
			t.Errorf("exists %s: %v", path, err)
		}
		if err := store.Remove(ctx, path); !errors.Is(err, ErrOutsideRoot) {
			t.Errorf("remove %s: %v", path, err)
		}
	}
}

func TestOperationsHonorCanceledContext(t *testing.T) {
	store, _ := newStore(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	path := store.VideoPath(1)

	if _, err := store.Read(ctx, path); !errors.Is(err, context.Canceled) {
		t.Errorf("read: %v", err)
	}
	if _, err := store.Exists(ctx, path); !errors.Is(err, context.Canceled) {
		t.Errorf("exists: %v", err)
	}
	if err := store.Remove(ctx, path); !errors.Is(err, context.Canceled) {
		t.Errorf("remove: %v", err)
	}
	if err := store.DeleteVersion(ctx, 1); !errors.Is(err, context.Canceled) {
		t.Errorf("delete: %v", err)
	}
}

func TestSaveSourceCopiesLargeStreams(t *testing.T) {
	store, _ := newStore(t)
	size := int64(8 << 20)

	if err := store.SaveSource(context.Background(), 8, io.LimitReader(zeroReader{}, size)); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(store.SourcePath(8))
	if err != nil || info.Size() != size {
		t.Fatalf("size=%d err=%v", info.Size(), err)
	}
}

type zeroReader struct{}

func (zeroReader) Read(buffer []byte) (int, error) {
	clear(buffer)
	return len(buffer), nil
}
