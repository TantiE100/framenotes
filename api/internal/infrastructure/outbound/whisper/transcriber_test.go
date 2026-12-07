package whisper

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

var _ ports.Transcriber = (*Transcriber)(nil)

const speechFile = "../../../../testdata/speech.wav"

func model(t *testing.T) string {
	t.Helper()
	path := os.Getenv("TEST_WHISPER_MODEL")
	if path == "" {
		t.Fatal("TEST_WHISPER_MODEL is not set; run the tests through make check in api/")
	}
	return path
}

func fold(text string) string {
	replacer := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u")
	return replacer.Replace(strings.ToLower(text))
}

func TestTranscribeKnownSentence(t *testing.T) {
	transcriber := NewTranscriber(model(t))

	segments, err := transcriber.Transcribe(context.Background(), speechFile)
	if err != nil {
		t.Fatal(err)
	}

	if len(segments) == 0 {
		t.Fatal("no segments")
	}
	var spoken []string
	for _, segment := range segments {
		if segment.Text != strings.TrimSpace(segment.Text) || strings.Contains(segment.Text, "  ") {
			t.Errorf("text is not clean: %q", segment.Text)
		}
		if segment.StartMs < 0 || segment.EndMs <= segment.StartMs {
			t.Errorf("invalid times %+v", segment)
		}
		spoken = append(spoken, segment.Text)
	}
	text := fold(strings.Join(spoken, " "))
	for _, word := range []string{"prueba", "logo", "derecha", "musica"} {
		if !strings.Contains(text, word) {
			t.Errorf("missing %q in %q", word, text)
		}
	}
	last := segments[len(segments)-1]
	if last.EndMs < 3500 || last.EndMs > 5500 {
		t.Errorf("last segment ends at %d ms, audio lasts about 4400 ms", last.EndMs)
	}
}

func TestTranscribeSilenceHasNoSpeech(t *testing.T) {
	silence := filepath.Join(t.TempDir(), "silence.wav")
	writeSilence(t, silence)

	segments, err := NewTranscriber(model(t)).Transcribe(context.Background(), silence)
	if err != nil {
		t.Fatal(err)
	}

	for _, segment := range segments {
		if strings.ContainsAny(segment.Text, "[]") {
			t.Errorf("marker leaked: %q", segment.Text)
		}
	}
}

func TestTranscribeMissingAudio(t *testing.T) {
	_, err := NewTranscriber(model(t)).Transcribe(context.Background(), filepath.Join(t.TempDir(), "missing.wav"))

	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestTranscribeFailsWithInvalidModel(t *testing.T) {
	invalid := filepath.Join(t.TempDir(), "model.bin")
	if err := os.WriteFile(invalid, []byte("not a model"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := NewTranscriber(invalid).Transcribe(context.Background(), speechFile)

	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestTranscribeFailsWithInvalidAudio(t *testing.T) {
	invalid := filepath.Join(t.TempDir(), "audio.wav")
	if err := os.WriteFile(invalid, []byte("not audio"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := NewTranscriber(model(t)).Transcribe(context.Background(), invalid); err == nil {
		t.Fatal("expected an error")
	}
}

func TestTranscribeHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := NewTranscriber(model(t)).Transcribe(ctx, speechFile)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}

func TestTranscribeFailsWhenBinaryIsMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	if _, err := NewTranscriber(model(t)).Transcribe(context.Background(), speechFile); err == nil {
		t.Fatal("expected an error")
	}
}

func TestParseCleansTextAndDropsNonSpeech(t *testing.T) {
	content := []byte(`{"transcription":[
		{"offsets":{"from":0,"to":1000},"text":" [MÚSICA] "},
		{"offsets":{"from":1000,"to":2500},"text":"  Hola,   mundo  [BLANK_AUDIO] "},
		{"offsets":{"from":2500,"to":3000},"text":" (música de fondo) "},
		{"offsets":{"from":3000,"to":4000},"text":" ♪ cantando ♪ "},
		{"offsets":{"from":4000,"to":5000},"text":" *aplausos* "},
		{"offsets":{"from":5000,"to":6000},"text":"\n"}
	]}`)

	segments, err := parse(content)
	if err != nil {
		t.Fatal(err)
	}

	want := []domain.TranscriptSegment{
		{StartMs: 1000, EndMs: 2500, Text: "Hola, mundo"},
		{StartMs: 3000, EndMs: 4000, Text: "cantando"},
	}
	if len(segments) != len(want) {
		t.Fatalf("got %+v", segments)
	}
	for index := range want {
		if segments[index] != want[index] {
			t.Errorf("segment %d: got %+v, want %+v", index, segments[index], want[index])
		}
	}
}

func TestParseEmptyTranscriptionIsNotAnError(t *testing.T) {
	segments, err := parse([]byte(`{"transcription":[]}`))

	if err != nil || len(segments) != 0 || segments == nil {
		t.Fatalf("segments=%v err=%v", segments, err)
	}
}

func TestParseRejectsInvalidOutput(t *testing.T) {
	for name, content := range map[string]string{
		"not json": "{",
		"no field": `{"result":{}}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parse([]byte(content)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
