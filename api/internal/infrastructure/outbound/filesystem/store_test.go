package filesystem

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"framenotes/api/internal/domain"
)

func TestUploadsBecomeTheMeetingSource(t *testing.T) {
	ctx := context.Background()
	store := NewStore(t.TempDir())
	upload, err := store.SaveUpload(ctx, strings.NewReader("recording"))
	if err != nil || !strings.HasSuffix(upload, ".partial") || filepath.Base(filepath.Dir(upload)) != "uploads" {
		t.Fatalf("%s %v", upload, err)
	}
	if _, err := store.SourcePath(ctx, 5); !errors.Is(err, domain.ErrMediaMissing) {
		t.Fatal("no source yet")
	}
	if err := store.AdoptUpload(ctx, upload, 5, "webm"); err != nil {
		t.Fatal(err)
	}
	source, err := store.SourcePath(ctx, 5)
	if err != nil || filepath.Base(source) != "source.webm" {
		t.Fatalf("%s %v", source, err)
	}
	if content, _ := store.Read(ctx, source); string(content) != "recording" {
		t.Fatal("content")
	}
	if exists, _ := store.Exists(ctx, upload); exists {
		t.Fatal("the upload moved")
	}
}

func TestAnInterruptedUploadLeavesNothing(t *testing.T) {
	store := NewStore(t.TempDir())
	_, err := store.SaveUpload(context.Background(), iotest.ErrReader(errors.New("connection reset")))
	if err == nil {
		t.Fatal("the failure is reported")
	}
	entries, _ := os.ReadDir(filepath.Join(store.root, "uploads"))
	if len(entries) != 0 {
		t.Fatalf("the partial file is deleted: %v", entries)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := store.SaveUpload(ctx, bytes.NewReader([]byte("x"))); !errors.Is(err, context.Canceled) {
		t.Fatalf("a cancelled upload stops: %v", err)
	}
	if entries, _ := os.ReadDir(filepath.Join(store.root, "uploads")); len(entries) != 0 {
		t.Fatal("a cancelled upload leaves nothing")
	}
}

func TestDiscardAndCleanUploads(t *testing.T) {
	ctx := context.Background()
	store := NewStore(t.TempDir())
	first, _ := store.SaveUpload(ctx, strings.NewReader("a"))
	second, _ := store.SaveUpload(ctx, strings.NewReader("b"))
	if err := store.DiscardUpload(ctx, first); err != nil {
		t.Fatal(err)
	}
	if err := store.DiscardUpload(ctx, first); err != nil {
		t.Fatal("discarding twice is fine")
	}
	if exists, _ := store.Exists(ctx, second); !exists {
		t.Fatal("the other upload stays")
	}
	if err := store.CleanUploads(ctx); err != nil {
		t.Fatal(err)
	}
	if exists, _ := store.Exists(ctx, second); exists {
		t.Fatal("cleaned")
	}
	if err := store.CleanUploads(ctx); err != nil {
		t.Fatal("cleaning nothing is fine")
	}
}

func TestPathsLiveInTheMeetingDirectory(t *testing.T) {
	store := NewStore("/srv/media")
	want := map[string]string{
		store.MediaPath(3):             "/srv/media/meetings/3/media.mp4",
		store.PosterPath(3):            "/srv/media/meetings/3/poster.jpg",
		store.AudioPath(3):             "/srv/media/meetings/3/audio.wav",
		store.ScenePath(3, 9):          "/srv/media/meetings/3/scenes/9.jpg",
		store.SceneThumbnailPath(3, 9): "/srv/media/meetings/3/scenes/9-thumb.jpg",
		store.ClipPath(3, 4):           "/srv/media/meetings/3/clips/4.mp4",
	}
	for got, expected := range want {
		if got != expected {
			t.Errorf("expected %s, got %s", expected, got)
		}
	}
}

func TestDeleting(t *testing.T) {
	ctx := context.Background()
	store := NewStore(t.TempDir())
	for _, path := range []string{store.MediaPath(1), store.ScenePath(1, 2), store.ClipPath(1, 3), store.ClipPath(1, 4)} {
		os.MkdirAll(filepath.Dir(path), 0o750)
		os.WriteFile(path, []byte("x"), 0o640)
	}
	if err := store.DeleteClip(ctx, 1, 3); err != nil {
		t.Fatal(err)
	}
	if exists, _ := store.Exists(ctx, store.ClipPath(1, 4)); !exists {
		t.Fatal("only that clip goes")
	}
	if err := store.RemoveScenes(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if exists, _ := store.Exists(ctx, store.ScenePath(1, 2)); exists {
		t.Fatal("scenes gone")
	}
	if exists, _ := store.Exists(ctx, store.MediaPath(1)); !exists {
		t.Fatal("media stays")
	}
	if err := store.DeleteMeeting(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if exists, _ := store.Exists(ctx, store.MediaPath(1)); exists {
		t.Fatal("meeting gone")
	}
	if err := store.DeleteMeeting(ctx, 1); err != nil {
		t.Fatal("deleting twice is fine")
	}
}

func TestPathsOutsideTheRootAreRefused(t *testing.T) {
	ctx := context.Background()
	store := NewStore(t.TempDir())
	outside := filepath.Join(t.TempDir(), "x")
	os.WriteFile(outside, []byte("x"), 0o640)
	if _, err := store.Read(ctx, outside); !errors.Is(err, ErrOutsideRoot) {
		t.Fatal("read")
	}
	if _, err := store.Exists(ctx, outside); !errors.Is(err, ErrOutsideRoot) {
		t.Fatal("exists")
	}
	if err := store.Remove(ctx, outside); !errors.Is(err, ErrOutsideRoot) {
		t.Fatal("remove")
	}
	if err := store.AdoptUpload(ctx, outside, 1, "mp4"); !errors.Is(err, ErrOutsideRoot) {
		t.Fatal("adopt")
	}
	if _, err := store.Read(ctx, filepath.Join(store.root, "missing")); err == nil {
		t.Fatal("a missing file fails")
	}
	if exists, err := store.Exists(ctx, store.root); err != nil || exists {
		t.Fatal("a directory is not a file")
	}
}

func TestACancelledContextStopsEverything(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	store := NewStore(t.TempDir())
	if _, err := store.SourcePath(ctx, 1); !errors.Is(err, context.Canceled) {
		t.Fatal("source")
	}
	if err := store.CleanUploads(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal("clean")
	}
	if err := store.DeleteMeeting(ctx, 1); !errors.Is(err, context.Canceled) {
		t.Fatal("delete")
	}
	if _, err := store.Read(ctx, store.MediaPath(1)); !errors.Is(err, context.Canceled) {
		t.Fatal("read")
	}
}
