package whisper

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"framenotes/api/internal/domain"
)

func model(t *testing.T) string {
	t.Helper()
	path := os.Getenv("TEST_WHISPER_MODEL")
	if path == "" {
		t.Fatal("TEST_WHISPER_MODEL is required: run the tests with make -C api check")
	}
	return path
}

func TestTranscribesSpeechWithWordTimes(t *testing.T) {
	words, err := NewTranscriber(model(t)).Transcribe(context.Background(), filepath.Join("testdata", "saludo.wav"))
	if err != nil {
		t.Fatal(err)
	}
	var text []string
	var previous int64
	for _, word := range words {
		text = append(text, word.Text)
		if word.StartMs < previous || word.EndMs <= word.StartMs || word.EndMs-word.StartMs > maxWordMs {
			t.Fatalf("times must go forward and stay within the cap: %+v", word)
		}
		previous = word.StartMs
	}
	joined := strings.ToLower(strings.Join(text, " "))
	for _, expected := range []string{"hola", "ventas", "trimestre"} {
		if !strings.Contains(joined, expected) {
			t.Errorf("missing %q in %q", expected, joined)
		}
	}
	if words[0].StartMs > 1500 {
		t.Fatalf("the first word starts near the beginning: %+v", words[0])
	}
}

func TestTranscribeFailures(t *testing.T) {
	transcriber := NewTranscriber(model(t))
	if _, err := transcriber.Transcribe(context.Background(), filepath.Join(t.TempDir(), "missing.wav")); err == nil {
		t.Fatal("a missing file fails")
	}
	garbage := filepath.Join(t.TempDir(), "x.wav")
	os.WriteFile(garbage, []byte("not audio"), 0o600)
	if _, err := transcriber.Transcribe(context.Background(), garbage); err == nil {
		t.Fatal("garbage fails")
	}
	if _, err := NewTranscriber("/nonexistent/model.bin").Transcribe(context.Background(), filepath.Join("testdata", "saludo.wav")); err == nil {
		t.Fatal("a missing model fails")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := transcriber.Transcribe(ctx, filepath.Join("testdata", "saludo.wav")); err == nil {
		t.Fatal("a cancelled context stops")
	}
}

const sample = `{"transcription":[{"tokens":[
 {"text":"[_BEG_]","offsets":{"from":0,"to":0},"t_dtw":-1},
 {"text":" Hola","offsets":{"from":0,"to":400},"t_dtw":30},
 {"text":" Luc","offsets":{"from":400,"to":700},"t_dtw":80},
 {"text":"ía","offsets":{"from":700,"to":900},"t_dtw":95},
 {"text":".","offsets":{"from":900,"to":950},"t_dtw":-1},
 {"text":" [Música]","offsets":{"from":950,"to":1200},"t_dtw":110},
 {"text":" (risas","offsets":{"from":1200,"to":1300},"t_dtw":120},
 {"text":" fuertes)","offsets":{"from":1300,"to":1400},"t_dtw":130},
 {"text":" ♪","offsets":{"from":1400,"to":1450},"t_dtw":140},
 {"text":" *aplausos*","offsets":{"from":1450,"to":1500},"t_dtw":145},
 {"text":" Vamos","offsets":{"from":1500,"to":1800},"t_dtw":400},
 {"text":" ya","offsets":{"from":1800,"to":1900},"t_dtw":390},
 {"text":" ","offsets":{"from":1900,"to":1900},"t_dtw":395},
 {"text":"<|endoftext|>","offsets":{"from":1900,"to":1900},"t_dtw":-1}
]}]}`

func TestParseBuildsWordsFromTokens(t *testing.T) {
	words, err := parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.Word{
		{Text: "Hola", StartMs: 150, EndMs: 650},
		{Text: "Lucía.", StartMs: 650, EndMs: 2150},
		{Text: "Vamos", StartMs: 3850, EndMs: 3950},
		{Text: "ya", StartMs: 3850, EndMs: 3950},
	}
	if !reflect.DeepEqual(words, want) {
		t.Fatalf("expected %+v\ngot      %+v", want, words)
	}
}

func TestParseRejectsBrokenOutput(t *testing.T) {
	if _, err := parse([]byte("{")); err == nil {
		t.Fatal("invalid json")
	}
	if _, err := parse([]byte("{}")); err == nil {
		t.Fatal("no transcription")
	}
	if words, err := parse([]byte(`{"transcription":[]}`)); err != nil || len(words) != 0 {
		t.Fatalf("silence is no words: %v %v", words, err)
	}
}

func TestTokensWithoutDTWFallBackToTheirOffsets(t *testing.T) {
	words, _ := parse([]byte(`{"transcription":[{"tokens":[{"text":" Hola","offsets":{"from":700,"to":900},"t_dtw":-1}]}]}`))
	if len(words) != 1 || words[0].StartMs != 700 || words[0].EndMs != 900 {
		t.Fatalf("%+v", words)
	}
}
