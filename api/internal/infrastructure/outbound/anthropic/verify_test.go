package anthropic

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"framenotes/api/internal/domain"
)

func verificationInput() domain.VerificationInput {
	comment := sampleComment(11, 125, "Ana", "Cambiar el logo por la versión azul")
	comment.Drawing = []domain.Stroke{{Tool: domain.DrawingToolRect, Points: []domain.Point{{X: 0.1, Y: 0.1}, {X: 0.3, Y: 0.2}}}}
	return domain.VerificationInput{
		Task:         domain.Task{ID: 3, Title: "Cambiar el logo por la versión azul", AtMs: 5000, CommentIDs: []int64{11}},
		Comments:     []domain.Comment{comment},
		BeforeNumber: 1,
		AfterNumber:  2,
		BeforeImage:  frameOne,
		AfterImage:   frameTwo,
		BeforeSpeech: []domain.TranscriptSegment{{StartMs: 3000, EndMs: 6000, Text: "Este es nuestro logo"}},
		AfterSpeech:  nil,
	}
}

const verdictJSON = `{"verdict":"resolved","explanation":"El logo ahora es azul en el cuadro nuevo."}`

func TestVerifyBuildsTheRequest(t *testing.T) {
	f := newFake(t, http.StatusOK, "application/json", okMessage(verdictJSON))

	if _, err := f.client().Verify(context.Background(), verificationInput()); err != nil {
		t.Fatal(err)
	}

	request := f.only(t)
	body := request.body
	if body["model"] != "claude-opus-5-5" || body["fallbacks"] != "default" {
		t.Errorf("model %v fallbacks %v", body["model"], body["fallbacks"])
	}
	if !strings.Contains(request.headers.Get("Anthropic-Beta"), "server-side-fallback-2026-07-01") {
		t.Errorf("beta header %q", request.headers.Get("Anthropic-Beta"))
	}
	if nested(t, body, "output_config", "effort") != "medium" {
		t.Errorf("effort %v", nested(t, body, "output_config"))
	}
	schema := nested(t, body, "output_config", "format", "schema")
	verdicts := toStrings(nested(t, schema, "properties", "verdict", "enum"))
	if strings.Join(verdicts, ",") != "resolved,unresolved,unconfirmed" {
		t.Errorf("verdicts %v", verdicts)
	}
	system := nested(t, body, "system").([]any)[0].(map[string]any)["text"].(string)
	for _, want := range []string{"unconfirmed", "música", "efectos de sonido", "recorte", "Solo usa resolved"} {
		if !strings.Contains(system, want) {
			t.Errorf("system prompt misses %q", want)
		}
	}
}

func TestVerifySendsLabeledFramesAndTranscripts(t *testing.T) {
	f := newFake(t, http.StatusOK, "application/json", okMessage(verdictJSON))

	if _, err := f.client().Verify(context.Background(), verificationInput()); err != nil {
		t.Fatal(err)
	}

	blocks := contentOf(t, f.only(t).body)
	before, after := textIndex(blocks, "Versión 1 (antes)"), textIndex(blocks, "Versión 2 (después)")
	if before == -1 || after == -1 {
		t.Fatalf("labels missing in %v", blocks)
	}
	if imageIndex(blocks, 0) != before+1 || imageIndex(blocks, 1) != after+1 || before > after {
		t.Errorf("each image must follow its label: before=%d after=%d", before, after)
	}
	var texts []string
	for _, block := range blocks {
		texts = append(texts, textOf(block))
	}
	all := strings.Join(texts, "\n")
	for _, want := range []string{
		"Tarea: Cambiar el logo por la versión azul", "Momento: 00:05", "Comentario 11, de Ana",
		"rectángulo con esquinas (0.10, 0.10) y (0.30, 0.20)",
		"[00:03–00:06] Este es nuestro logo",
		"Transcripción de la versión 2 (después) alrededor de ese momento:\n(sin voz en este tramo)",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("content misses %q:\n%s", want, all)
		}
	}
}

func TestVerifyParsesEveryVerdict(t *testing.T) {
	for _, verdict := range []domain.Verdict{domain.VerdictResolved, domain.VerdictUnresolved, domain.VerdictUnconfirmed} {
		t.Run(string(verdict), func(t *testing.T) {
			f := newFake(t, http.StatusOK, "application/json", okMessage(`{"verdict":"`+string(verdict)+`","explanation":"  Se ve igual.  "}`))

			result, err := f.client().Verify(context.Background(), verificationInput())

			if err != nil || result.Verdict != verdict || result.Explanation != "Se ve igual." {
				t.Fatalf("result=%+v err=%v", result, err)
			}
		})
	}
}

func TestVerifyRejectsMalformedPayloads(t *testing.T) {
	cases := map[string]string{
		"not json":            `texto`,
		"unknown verdict":     `{"verdict":"maybe","explanation":"x"}`,
		"missing verdict":     `{"explanation":"x"}`,
		"missing explanation": `{"verdict":"resolved"}`,
		"blank explanation":   `{"verdict":"resolved","explanation":"  "}`,
		"unknown field":       `{"verdict":"resolved","explanation":"x","confidence":1}`,
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFake(t, http.StatusOK, "application/json", okMessage(payload))

			_, err := f.client().Verify(context.Background(), verificationInput())

			if !errors.Is(err, ErrInvalidResponse) {
				t.Fatalf("got %v, want ErrInvalidResponse", err)
			}
		})
	}
}

func TestVerifyRequiresBothFrames(t *testing.T) {
	for name, mutate := range map[string]func(*domain.VerificationInput){
		"before": func(input *domain.VerificationInput) { input.BeforeImage = nil },
		"after":  func(input *domain.VerificationInput) { input.AfterImage = nil },
	} {
		t.Run(name, func(t *testing.T) {
			f := newFake(t, http.StatusOK, "application/json", okMessage(verdictJSON))
			input := verificationInput()
			mutate(&input)

			_, err := f.client().Verify(context.Background(), input)

			if !errors.Is(err, ErrInvalidInput) || len(f.requests) != 0 {
				t.Fatalf("err=%v requests=%d", err, len(f.requests))
			}
		})
	}
}
