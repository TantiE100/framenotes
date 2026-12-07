package whisper

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"framenotes/api/internal/domain"
)

const (
	whisperBinary   = "whisper-cli"
	autoLanguage    = "auto"
	outputBase      = "transcript"
	stderrTailBytes = 600
)

var nonSpeech = regexp.MustCompile(`\[[^\]]*\]|\([^)]*\)|\*[^*]*\*|[♪♫]`)

type Transcriber struct {
	modelPath string
	threads   int
}

func NewTranscriber(modelPath string) *Transcriber {
	return &Transcriber{modelPath: modelPath, threads: runtime.NumCPU()}
}

type output struct {
	Transcription []struct {
		Offsets struct {
			From int64 `json:"from"`
			To   int64 `json:"to"`
		} `json:"offsets"`
		Text string `json:"text"`
	} `json:"transcription"`
}

func (t *Transcriber) Transcribe(ctx context.Context, audioPath string) ([]domain.TranscriptSegment, error) {
	if _, err := os.Stat(audioPath); err != nil {
		return nil, fmt.Errorf("transcribe input: %w", err)
	}
	directory, err := os.MkdirTemp("", "whisper-")
	if err != nil {
		return nil, fmt.Errorf("create whisper output directory: %w", err)
	}
	defer func() { _ = os.RemoveAll(directory) }()

	base := filepath.Join(directory, outputBase)
	command := exec.CommandContext(ctx, whisperBinary,
		"-m", t.modelPath,
		"-f", audioPath,
		"-l", autoLanguage,
		"-t", strconv.Itoa(t.threads),
		"-oj",
		"-of", base,
		"-np",
	)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	runErr := command.Run()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if runErr != nil {
		return nil, fmt.Errorf("%s: %w: %s", whisperBinary, runErr, tail(stderr.Bytes()))
	}

	content, err := os.ReadFile(base + ".json")
	if err != nil {
		return nil, fmt.Errorf("read whisper output: %w", err)
	}
	return parse(content)
}

func parse(content []byte) ([]domain.TranscriptSegment, error) {
	var parsed output
	if err := json.Unmarshal(content, &parsed); err != nil {
		return nil, fmt.Errorf("parse whisper output: %w", err)
	}
	if parsed.Transcription == nil {
		return nil, errors.New("parse whisper output: missing transcription")
	}
	segments := make([]domain.TranscriptSegment, 0, len(parsed.Transcription))
	for _, item := range parsed.Transcription {
		text := clean(item.Text)
		if text == "" {
			continue
		}
		segments = append(segments, domain.TranscriptSegment{
			StartMs: item.Offsets.From,
			EndMs:   item.Offsets.To,
			Text:    text,
		})
	}
	return segments, nil
}

func clean(text string) string {
	return strings.Join(strings.Fields(nonSpeech.ReplaceAllString(text, " ")), " ")
}

func tail(output []byte) string {
	text := strings.TrimSpace(string(output))
	if len(text) > stderrTailBytes {
		text = text[len(text)-stderrTailBytes:]
	}
	return text
}
