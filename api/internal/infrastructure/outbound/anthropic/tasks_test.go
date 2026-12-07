package anthropic

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"

	"framenotes/api/internal/domain"
)

var (
	frameOne = []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x01}
	frameTwo = []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x02}
)

func taskInput() domain.TaskInput {
	first := sampleComment(11, 125, "Ana", "Cambiar el logo por la versión azul")
	first.Drawing = []domain.Stroke{
		{Tool: domain.DrawingToolRect, Points: []domain.Point{{X: 0.1, Y: 0.2}, {X: 0.4, Y: 0.5}}},
		{Tool: domain.DrawingToolArrow, Points: []domain.Point{{X: 0.5, Y: 0.5}, {X: 0.7, Y: 0.6}}},
		{Tool: domain.DrawingToolPen, Points: []domain.Point{{X: 0.2, Y: 0.8}, {X: 0.3, Y: 0.9}, {X: 0.25, Y: 0.85}}},
	}
	return domain.TaskInput{
		Project:       sampleProject(),
		VersionNumber: 2,
		Comments: []domain.CommentFrame{
			{Comment: first, AtMs: 5000, Image: frameOne},
			{Comment: sampleComment(12, 1500, "Luis", "Se ve genial"), AtMs: 60000, Image: frameTwo},
		},
	}
}

const proposalJSON = `{"tasks":[{"title":"Cambiar el logo por la versión azul","comment_ids":[11]}],"no_change":[12]}`

func TestProposeBuildsTheRequest(t *testing.T) {
	f := newFake(t, http.StatusOK, "application/json", okMessage(proposalJSON))

	if _, err := f.client().Propose(context.Background(), taskInput()); err != nil {
		t.Fatal(err)
	}

	request := f.only(t)
	if request.path != "/v1/messages" {
		t.Errorf("path %s", request.path)
	}
	if request.headers.Get("Authorization") != "Bearer "+testKey {
		t.Errorf("api key header missing: %v", request.headers)
	}
	if !strings.Contains(request.headers.Get("Anthropic-Beta"), "server-side-fallback-2026-07-01") {
		t.Errorf("beta header %q", request.headers.Get("Anthropic-Beta"))
	}
	body := request.body
	if body["model"] != "claude-opus-5-5" {
		t.Errorf("model %v", body["model"])
	}
	if body["fallbacks"] != "default" {
		t.Errorf("fallbacks %v", body["fallbacks"])
	}
	if nested(t, body, "thinking", "type") != "adaptive" {
		t.Errorf("thinking %v", body["thinking"])
	}
	if nested(t, body, "output_config", "effort") != "medium" {
		t.Errorf("effort %v", nested(t, body, "output_config"))
	}
	if body["stream"] == true {
		t.Error("the request must not stream")
	}
	if nested(t, body, "output_config", "format", "type") != "json_schema" {
		t.Errorf("format %v", nested(t, body, "output_config", "format"))
	}
	schema := nested(t, body, "output_config", "format", "schema")
	if got := nested(t, schema, "required"); !slices.Equal(toStrings(got), []string{"tasks", "no_change"}) {
		t.Errorf("schema required %v", got)
	}
	if nested(t, schema, "properties", "tasks", "items", "properties", "comment_ids", "type") != "array" {
		t.Errorf("schema %v", schema)
	}
	if nested(t, schema, "additionalProperties") != false {
		t.Error("schema allows additional properties")
	}
}

func toStrings(value any) []string {
	var out []string
	for _, item := range value.([]any) {
		out = append(out, item.(string))
	}
	return out
}

func TestProposeSendsEachCommentWithItsFrame(t *testing.T) {
	f := newFake(t, http.StatusOK, "application/json", okMessage(proposalJSON))

	if _, err := f.client().Propose(context.Background(), taskInput()); err != nil {
		t.Fatal(err)
	}

	blocks := contentOf(t, f.only(t).body)
	var images [][]byte
	var texts []string
	for _, block := range blocks {
		switch block["type"] {
		case "image":
			if nested(t, block, "source", "media_type") != "image/jpeg" || nested(t, block, "source", "type") != "base64" {
				t.Errorf("image source %v", block["source"])
			}
			decoded, err := base64.StdEncoding.DecodeString(nested(t, block, "source", "data").(string))
			if err != nil {
				t.Fatal(err)
			}
			images = append(images, decoded)
		case "text":
			texts = append(texts, textOf(block))
		}
	}
	if len(images) != 2 || string(images[0]) != string(frameOne) || string(images[1]) != string(frameTwo) {
		t.Fatalf("images %v", images)
	}
	all := strings.Join(texts, "\n")
	for _, want := range []string{
		"Spot de verano", "Comentario 11", "Momento: 00:05", "Autor: Ana", "Cambiar el logo por la versión azul",
		"rectángulo con esquinas (0.10, 0.20) y (0.40, 0.50)",
		"flecha desde (0.50, 0.50) hasta (0.70, 0.60)",
		"trazo libre de 3 puntos desde (0.20, 0.80) hasta (0.25, 0.85)",
		"Comentario 12", "Momento: 01:00", "Autor: Luis", "Dibujo: ninguno",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("content misses %q:\n%s", want, all)
		}
	}
	if textIndex(blocks, "Comentario 11") > imageIndex(blocks, 0) || imageIndex(blocks, 0) > textIndex(blocks, "Comentario 12") {
		t.Error("the image must follow its comment")
	}
}

func textIndex(blocks []map[string]any, fragment string) int {
	for index, block := range blocks {
		if strings.Contains(textOf(block), fragment) {
			return index
		}
	}
	return -1
}

func imageIndex(blocks []map[string]any, position int) int {
	count := 0
	for index, block := range blocks {
		if block["type"] == "image" {
			if count == position {
				return index
			}
			count++
		}
	}
	return -1
}

func TestProposeInstructionsInSpanish(t *testing.T) {
	f := newFake(t, http.StatusOK, "application/json", okMessage(proposalJSON))

	if _, err := f.client().Propose(context.Background(), taskInput()); err != nil {
		t.Fatal(err)
	}

	system := nested(t, f.only(t).body, "system").([]any)
	text := system[0].(map[string]any)["text"].(string)
	for _, want := range []string{"infinitivo", "agrúpalos", "una tarea por cada cosa", "no_change"} {
		if !strings.Contains(text, want) {
			t.Errorf("system prompt misses %q", want)
		}
	}
}

func TestProposeSkipsMissingImages(t *testing.T) {
	f := newFake(t, http.StatusOK, "application/json", okMessage(proposalJSON))
	input := taskInput()
	input.Comments[1].Image = nil

	if _, err := f.client().Propose(context.Background(), input); err != nil {
		t.Fatal(err)
	}

	blocks := contentOf(t, f.only(t).body)
	if imageIndex(blocks, 1) != -1 || imageIndex(blocks, 0) == -1 {
		t.Errorf("unexpected images in %v", blocks)
	}
	if textIndex(blocks, "Cuadro: no disponible") == -1 {
		t.Error("missing frame is not reported")
	}
}

func TestProposeParsesTheProposal(t *testing.T) {
	body := `{"tasks":[{"title":"Cambiar el logo","comment_ids":[11,13]},{"title":"Acortar la intro","comment_ids":[11]}],"no_change":[12]}`
	f := newFake(t, http.StatusOK, "application/json", okMessage(body))

	proposal, err := f.client().Propose(context.Background(), taskInput())
	if err != nil {
		t.Fatal(err)
	}

	want := domain.TaskProposal{
		Tasks: []domain.ProposedTask{
			{Title: "Cambiar el logo", CommentIDs: []int64{11, 13}},
			{Title: "Acortar la intro", CommentIDs: []int64{11}},
		},
		NoChange: []int64{12},
	}
	if len(proposal.Tasks) != 2 || proposal.Tasks[0].Title != want.Tasks[0].Title ||
		!slices.Equal(proposal.Tasks[0].CommentIDs, want.Tasks[0].CommentIDs) ||
		!slices.Equal(proposal.Tasks[1].CommentIDs, want.Tasks[1].CommentIDs) ||
		!slices.Equal(proposal.NoChange, want.NoChange) {
		t.Errorf("got %+v", proposal)
	}
}

func TestProposeAcceptsEmptyLists(t *testing.T) {
	f := newFake(t, http.StatusOK, "application/json", okMessage(`{"tasks":[],"no_change":[]}`))

	proposal, err := f.client().Propose(context.Background(), taskInput())

	if err != nil || len(proposal.Tasks) != 0 || len(proposal.NoChange) != 0 {
		t.Fatalf("proposal=%+v err=%v", proposal, err)
	}
}

func TestProposeRejectsMalformedPayloads(t *testing.T) {
	cases := map[string]string{
		"not json":           `no es json`,
		"missing tasks":      `{"no_change":[]}`,
		"missing no_change":  `{"tasks":[]}`,
		"missing title":      `{"tasks":[{"comment_ids":[1]}],"no_change":[]}`,
		"missing ids":        `{"tasks":[{"title":"Cambiar"}],"no_change":[]}`,
		"wrong id type":      `{"tasks":[{"title":"Cambiar","comment_ids":["a"]}],"no_change":[]}`,
		"unknown field":      `{"tasks":[],"no_change":[],"extra":1}`,
		"trailing structure": `[]`,
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFake(t, http.StatusOK, "application/json", okMessage(payload))

			_, err := f.client().Propose(context.Background(), taskInput())

			if !errors.Is(err, ErrInvalidResponse) {
				t.Fatalf("got %v, want ErrInvalidResponse", err)
			}
		})
	}
}

func TestProposeRejectsInputWithoutComments(t *testing.T) {
	f := newFake(t, http.StatusOK, "application/json", okMessage(proposalJSON))

	_, err := f.client().Propose(context.Background(), domain.TaskInput{Project: sampleProject(), VersionNumber: 1})

	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("got %v", err)
	}
	if len(f.requests) != 0 {
		t.Error("a request was sent")
	}
}

func TestStructuredCallsTranslateStopReasons(t *testing.T) {
	cases := map[string]struct {
		body string
		want error
	}{
		"refusal":      {messageBody("refusal", `{"type":"refusal","category":"cyber","explanation":"declined"}`, ""), ErrRefused},
		"refusal text": {messageBody("refusal", `null`, "no puedo ayudar"), ErrRefused},
		"max tokens":   {messageBody("max_tokens", "null", `{"tasks":[`), ErrTruncated},
		"tool use":     {messageBody("tool_use", "null", proposalJSON), ErrInvalidResponse},
		"no content":   {messageBody("end_turn", "null", ""), ErrInvalidResponse},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFake(t, http.StatusOK, "application/json", test.body)

			_, proposeErr := f.client().Propose(context.Background(), taskInput())
			_, verifyErr := f.client().Verify(context.Background(), verificationInput())

			if !errors.Is(proposeErr, test.want) {
				t.Errorf("propose: got %v, want %v", proposeErr, test.want)
			}
			if !errors.Is(verifyErr, test.want) {
				t.Errorf("verify: got %v, want %v", verifyErr, test.want)
			}
		})
	}
}

func TestRefusalReportsTheCategory(t *testing.T) {
	f := newFake(t, http.StatusOK, "application/json", messageBody("refusal", `{"type":"refusal","category":"bio","explanation":"declined"}`, ""))

	_, err := f.client().Propose(context.Background(), taskInput())

	if err == nil || !strings.Contains(err.Error(), "bio") {
		t.Fatalf("got %v", err)
	}
}

func TestStructuredCallsTranslateHTTPErrors(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusTooManyRequests, http.StatusInternalServerError, 529} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			f := newFake(t, status, "application/json", `{"type":"error","error":{"type":"api_error","message":"boom"}}`)

			_, err := f.client().Propose(context.Background(), taskInput())

			var apiError *sdk.Error
			if !errors.As(err, &apiError) || apiError.StatusCode != status {
				t.Fatalf("got %v", err)
			}
			if errors.Is(err, ErrRefused) || errors.Is(err, ErrInvalidResponse) {
				t.Error("an HTTP error must not look like a content error")
			}
		})
	}
}

func TestStructuredCallsHonorCancellation(t *testing.T) {
	f := newFake(t, http.StatusOK, "application/json", okMessage(proposalJSON))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := f.client().Propose(ctx, taskInput())

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
