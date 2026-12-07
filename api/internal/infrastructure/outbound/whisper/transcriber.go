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
	startLeadMs     = 150
	maxWordMs       = 1500
	minWordMs       = 100
	tokenUnitMs     = 10
)

type Transcriber struct {
	modelPath string
	threads   int
}

func NewTranscriber(modelPath string) *Transcriber {
	return &Transcriber{modelPath: modelPath, threads: runtime.NumCPU()}
}

type output struct {
	Transcription []struct {
		Tokens []token `json:"tokens"`
	} `json:"transcription"`
}

type token struct {
	Text    string `json:"text"`
	Offsets struct {
		From int64 `json:"from"`
		To   int64 `json:"to"`
	} `json:"offsets"`
	DTW int64 `json:"t_dtw"`
}

func (t *Transcriber) Transcribe(ctx context.Context, audioPath string) ([]domain.Word, error) {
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
		"-ojf",
		"-dtw", "small",
		"-nfa",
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

type rawWord struct {
	text    string
	startMs int64
	endMs   int64
}

func parse(content []byte) ([]domain.Word, error) {
	var parsed output
	if err := json.Unmarshal(content, &parsed); err != nil {
		return nil, fmt.Errorf("parse whisper output: %w", err)
	}
	if parsed.Transcription == nil {
		return nil, errors.New("parse whisper output: missing transcription")
	}
	var raw []rawWord
	for _, segment := range parsed.Transcription {
		for _, item := range segment.Tokens {
			if isSpecial(item.Text) {
				continue
			}
			if strings.HasPrefix(item.Text, " ") || len(raw) == 0 {
				raw = append(raw, rawWord{text: strings.TrimSpace(item.Text), startMs: tokenStart(item), endMs: item.Offsets.To})
				continue
			}
			last := &raw[len(raw)-1]
			last.text += item.Text
			last.endMs = item.Offsets.To
		}
	}
	return buildWords(raw), nil
}

func isSpecial(text string) bool {
	return strings.HasPrefix(text, "[_") || strings.HasPrefix(text, "<|")
}

func tokenStart(item token) int64 {
	if item.DTW < 0 {
		return item.Offsets.From
	}
	return max(0, item.DTW*tokenUnitMs-startLeadMs)
}

func buildWords(raw []rawWord) []domain.Word {
	var kept []rawWord
	var closing string
	for _, word := range raw {
		if word.text == "" {
			continue
		}
		if closing != "" {
			if strings.HasSuffix(word.text, closing) {
				closing = ""
			}
			continue
		}
		if skip, closer := nonSpeech(word.text); skip {
			closing = closer
			continue
		}
		kept = append(kept, word)
	}
	words := make([]domain.Word, 0, len(kept))
	var previousStart int64
	for index, word := range kept {
		start := max(word.startMs, previousStart)
		end := word.endMs
		if index+1 < len(kept) {
			end = max(kept[index+1].startMs, start)
		}
		end = min(end, start+maxWordMs)
		if end <= start {
			end = start + minWordMs
		}
		words = append(words, domain.Word{Text: word.text, StartMs: start, EndMs: end})
		previousStart = start
	}
	return words
}

func nonSpeech(text string) (bool, string) {
	if strings.Trim(text, "♪♫") == "" {
		return true, ""
	}
	for opening, closer := range map[string]string{"[": "]", "(": ")", "*": "*"} {
		if !strings.HasPrefix(text, opening) {
			continue
		}
		if len(text) > 1 && strings.HasSuffix(text, closer) {
			return true, ""
		}
		return true, closer
	}
	return false, ""
}

func tail(output []byte) string {
	text := strings.TrimSpace(string(output))
	if len(text) > stderrTailBytes {
		text = text[len(text)-stderrTailBytes:]
	}
	return text
}
