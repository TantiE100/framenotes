package filesystem_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"framenotes/api/internal/infrastructure/outbound/filesystem"
)

func TestUploadLifecycle(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	store := filesystem.NewStore(root)
	path, size, err := store.SaveUpload(ctx, strings.NewReader("hola mundo"), 100)
	if err != nil || size != 10 || !strings.HasPrefix(path, root) {
		t.Fatalf("%v", err)
	}
	head, err := store.Head(ctx, path, 4)
	if err != nil || string(head) != "hola" {
		t.Fatal("head")
	}
	if head, _ := store.Head(ctx, path, 100); string(head) != "hola mundo" {
		t.Fatal("short head")
	}
	adopted, err := store.Adopt(ctx, path, "datasets", 5, ".csv")
	if err != nil || filepath.Base(adopted) != "5.csv" {
		t.Fatalf("%v", err)
	}
	data, err := store.Read(ctx, adopted)
	if err != nil || string(data) != "hola mundo" {
		t.Fatal("read")
	}
	copied, err := store.Copy(ctx, adopted, "datasets", 6, "csv")
	if err != nil {
		t.Fatal(err)
	}
	if copied == adopted {
		t.Fatal("copy path")
	}
	written, err := store.Write(ctx, "exports", 7, "", []byte("x"))
	if err != nil || filepath.Base(written) != "7" {
		t.Fatal("write")
	}
	for _, target := range []string{adopted, copied, written} {
		if err := store.Remove(ctx, target); err != nil {
			t.Fatal(err)
		}
		if err := store.Remove(ctx, target); err != nil {
			t.Fatal("removing twice must be fine")
		}
	}
}

func TestUploadLimitAndCancel(t *testing.T) {
	ctx := context.Background()
	store := filesystem.NewStore(t.TempDir())
	if _, _, err := store.SaveUpload(ctx, bytes.NewReader(make([]byte, 50)), 10); err == nil {
		t.Fatal("limit")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, _, err := store.SaveUpload(cancelled, strings.NewReader("x"), 10); err == nil {
		t.Fatal("cancelled upload")
	}
	if _, err := store.Write(cancelled, "x", 1, "", nil); err == nil {
		t.Fatal("cancelled write")
	}
}

func TestPathsOutsideTheRoot(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	store := filesystem.NewStore(root)
	outside := filepath.Join(os.TempDir(), "fuera.txt")
	if _, err := store.Read(ctx, outside); !errors.Is(err, filesystem.ErrOutsideRoot) {
		t.Fatalf("%v", err)
	}
	if _, err := store.Head(ctx, outside, 1); !errors.Is(err, filesystem.ErrOutsideRoot) {
		t.Fatal("head")
	}
	if _, err := store.Adopt(ctx, outside, "x", 1, ""); !errors.Is(err, filesystem.ErrOutsideRoot) {
		t.Fatal("adopt")
	}
	if err := store.Remove(ctx, outside); !errors.Is(err, filesystem.ErrOutsideRoot) {
		t.Fatal("remove")
	}
	if _, err := store.Copy(ctx, outside, "x", 1, ""); err == nil {
		t.Fatal("copy")
	}
	if _, err := store.Head(ctx, filepath.Join(root, "nada"), 1); err == nil {
		t.Fatal("missing head")
	}
}
