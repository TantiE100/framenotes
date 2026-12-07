package sherpa

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func models(t *testing.T) (string, string) {
	t.Helper()
	segmentation, embedding := os.Getenv("TEST_DIARIZATION_SEGMENTATION_MODEL"), os.Getenv("TEST_DIARIZATION_EMBEDDING_MODEL")
	if segmentation == "" || embedding == "" {
		t.Fatal("TEST_DIARIZATION_SEGMENTATION_MODEL and TEST_DIARIZATION_EMBEDDING_MODEL are required: run the tests with make -C api check")
	}
	return segmentation, embedding
}

func TestSeparatesTwoVoices(t *testing.T) {
	turns, err := NewDiarizer(models(t)).Diarize(context.Background(), filepath.Join("testdata", "dialogo.wav"))
	if err != nil {
		t.Fatal(err)
	}
	groups := map[int]bool{}
	var previous int64
	for _, turn := range turns {
		groups[turn.Group] = true
		if turn.EndMs <= turn.StartMs || turn.StartMs < previous-1 {
			t.Fatalf("turns go forward in time: %+v", turn)
		}
		previous = turn.StartMs
	}
	if len(groups) != 2 {
		t.Fatalf("two voices make two groups, got %d in %+v", len(groups), turns)
	}
	if turns[0].StartMs > 1500 || turns[len(turns)-1].EndMs < 15000 {
		t.Fatalf("the turns cover the speech: %+v", turns)
	}
}

func TestSilenceHasNoTurns(t *testing.T) {
	turns, err := NewDiarizer(models(t)).Diarize(context.Background(), filepath.Join("testdata", "silencio.wav"))
	if err != nil || len(turns) != 0 {
		t.Fatalf("%+v %v", turns, err)
	}
}

func TestDiarizeFailures(t *testing.T) {
	segmentation, embedding := models(t)
	audio := filepath.Join("testdata", "silencio.wav")
	if _, err := NewDiarizer(segmentation, embedding).Diarize(context.Background(), filepath.Join(t.TempDir(), "missing.wav")); err == nil {
		t.Fatal("a missing file fails")
	}
	if _, err := NewDiarizer("/nonexistent.onnx", embedding).Diarize(context.Background(), audio); !errors.Is(err, ErrInvalidModels) {
		t.Fatalf("missing models: %v", err)
	}
	garbage := filepath.Join(t.TempDir(), "x.wav")
	os.WriteFile(garbage, []byte("not audio"), 0o600)
	if _, err := NewDiarizer(segmentation, embedding).Diarize(context.Background(), garbage); !errors.Is(err, ErrUnreadable) {
		t.Fatalf("garbage: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := NewDiarizer(segmentation, embedding).Diarize(ctx, audio); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled: %v", err)
	}
}
