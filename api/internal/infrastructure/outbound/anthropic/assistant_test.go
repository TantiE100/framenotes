package anthropic

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"

	"framenotes/api/internal/domain"
)

func sampleDigest() domain.ProjectDigest {
	versionOne := sampleVersion(100, 1)
	versionOne.Decision = domain.DecisionChangesRequested
	versionOne.DecidedBy = "Ana"
	versionOne.DecidedAt = decidedAt()
	versionTwo := sampleVersion(200, 2)
	failed := sampleVersion(300, 3)
	failed.Status = domain.VersionStatusFailed
	failed.Failure = "El video dura más de 10 minutos"
	drawn := sampleComment(11, 125, "Ana", "Cambiar el logo")
	drawn.Drawing = []domain.Stroke{{Tool: domain.DrawingToolArrow, Points: []domain.Point{{X: 0.5, Y: 0.5}, {X: 0.6, Y: 0.6}}}}
	praise := sampleComment(12, 1500, "Luis", "Se ve genial")
	praise.NoChange = true
	confirmedAt := decidedAt()

	return domain.ProjectDigest{
		Project: sampleProject(),
		Status:  domain.ProjectStatusInReview,
		Versions: []domain.VersionDigest{
			{
				Version:    versionOne,
				Comments:   []domain.Comment{drawn, praise},
				Transcript: []domain.TranscriptSegment{{StartMs: 83000, EndMs: 86000, Text: "Bienvenidos a nuestro verano"}},
			},
			{Version: versionTwo},
			{Version: failed},
		},
		Tasks: []domain.TaskView{
			{
				Task:         domain.Task{ID: 1, Title: "Cambiar el logo", AtMs: 5000, CommentIDs: []int64{11}},
				OriginNumber: 1,
				Status:       domain.TaskStatusClosed,
				Verification: &domain.Verification{
					VersionID: 200, Status: domain.VerificationStatusDone, Verdict: domain.VerdictResolved,
					Explanation: "El logo ahora es azul.", Confirmation: domain.ConfirmationClosed, ConfirmedBy: "Ana", ConfirmedAt: confirmedAt,
				},
			},
			{
				Task:         domain.Task{ID: 2, Title: "Subir la música", AtMs: 60000, CommentIDs: []int64{11, 12}},
				OriginNumber: 1,
				Status:       domain.TaskStatusOpen,
				Carried:      true,
				Verification: &domain.Verification{VersionID: 200, Status: domain.VerificationStatusPending},
			},
			{Task: domain.Task{ID: 3, Title: "Acortar la intro", AtMs: 1000}, OriginNumber: 2, Status: domain.TaskStatusOpen},
			{
				Task:         domain.Task{ID: 4, Title: "Revisar el final", AtMs: 90000},
				OriginNumber: 2,
				Status:       domain.TaskStatusOpen,
				Verification: &domain.Verification{VersionID: 200, Status: domain.VerificationStatusFailed},
			},
		},
	}
}

func question(text string) []domain.ChatMessage {
	return []domain.ChatMessage{{Role: domain.ChatRoleUser, Content: text}}
}

func collect(into *[]string) func(string) error {
	return func(delta string) error {
		*into = append(*into, delta)
		return nil
	}
}

func TestAnswerBuildsTheRequest(t *testing.T) {
	f := newFake(t, http.StatusOK, "text/event-stream", streamBody("end_turn", "null", "Hola"))
	conversation := []domain.ChatMessage{
		{Role: domain.ChatRoleUser, Content: "¿Cómo va el proyecto?"},
		{Role: domain.ChatRoleAssistant, Content: "Está en revisión."},
		{Role: domain.ChatRoleUser, Content: "¿Qué falta?"},
	}

	if err := f.client().Answer(context.Background(), sampleDigest(), conversation, collect(new([]string))); err != nil {
		t.Fatal(err)
	}

	request := f.only(t)
	body := request.body
	if body["model"] != "claude-opus-5-5" || body["stream"] != true || body["fallbacks"] != "default" {
		t.Errorf("model %v stream %v fallbacks %v", body["model"], body["stream"], body["fallbacks"])
	}
	if !strings.Contains(request.headers.Get("Anthropic-Beta"), "server-side-fallback-2026-07-01") {
		t.Errorf("beta header %q", request.headers.Get("Anthropic-Beta"))
	}
	if nested(t, body, "output_config", "effort") != "low" {
		t.Errorf("effort %v", nested(t, body, "output_config"))
	}
	if nested(t, body, "thinking", "type") != "adaptive" {
		t.Errorf("thinking %v", body["thinking"])
	}
	messages := body["messages"].([]any)
	if len(messages) != 3 {
		t.Fatalf("messages %v", messages)
	}
	for index, role := range []string{"user", "assistant", "user"} {
		if messages[index].(map[string]any)["role"] != role {
			t.Errorf("message %d role %v", index, messages[index].(map[string]any)["role"])
		}
	}
	last := messages[2].(map[string]any)["content"].([]any)[0].(map[string]any)
	if last["text"] != "¿Qué falta?" {
		t.Errorf("last message %v", last)
	}
}

func TestAnswerCachesTheDigestInTheSystemMessage(t *testing.T) {
	f := newFake(t, http.StatusOK, "text/event-stream", streamBody("end_turn", "null", "Hola"))

	if err := f.client().Answer(context.Background(), sampleDigest(), question("Hola"), collect(new([]string))); err != nil {
		t.Fatal(err)
	}

	system := nested(t, f.only(t).body, "system").([]any)
	if len(system) != 2 {
		t.Fatalf("system blocks %d", len(system))
	}
	rules, digest := system[0].(map[string]any), system[1].(map[string]any)
	if _, cached := rules["cache_control"]; cached {
		t.Error("rules must come before the cache breakpoint")
	}
	if nested(t, digest, "cache_control", "type") != "ephemeral" {
		t.Errorf("digest cache control %v", digest["cache_control"])
	}
	for _, want := range []string{"español", "[v2 · 01:23]", "solo consultas", "declina en una sola oración", "No inventes"} {
		if !strings.Contains(strings.ToLower(rules["text"].(string)), strings.ToLower(want)) {
			t.Errorf("rules miss %q", want)
		}
	}
	if !strings.Contains(digest["text"].(string), "Spot de verano") {
		t.Error("digest is not in the cached block")
	}
}

func TestAnswerSystemIsStableAcrossQuestions(t *testing.T) {
	f := newFake(t, http.StatusOK, "text/event-stream", streamBody("end_turn", "null", "Hola"))
	client := f.client()

	for _, text := range []string{"Primera pregunta", "Segunda pregunta"} {
		if err := client.Answer(context.Background(), sampleDigest(), question(text), collect(new([]string))); err != nil {
			t.Fatal(err)
		}
	}

	if len(f.requests) != 2 {
		t.Fatalf("requests %d", len(f.requests))
	}
	first, _ := nested(t, f.requests[0].body, "system").([]any)[1].(map[string]any)["text"].(string)
	second, _ := nested(t, f.requests[1].body, "system").([]any)[1].(map[string]any)["text"].(string)
	if first != second {
		t.Error("the digest changed between identical projects: the cache would miss")
	}
}

func TestAnswerStreamsEachDelta(t *testing.T) {
	f := newFake(t, http.StatusOK, "text/event-stream", streamBody("end_turn", "null", "El cliente pidió ", "cambiar el logo ", "[v1 · 00:05]."))
	var deltas []string

	err := f.client().Answer(context.Background(), sampleDigest(), question("¿Qué pidió?"), collect(&deltas))

	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(deltas, "|") != "El cliente pidió |cambiar el logo |[v1 · 00:05]." {
		t.Errorf("deltas %q", deltas)
	}
}

func TestAnswerStopsWhenEmitFails(t *testing.T) {
	f := newFake(t, http.StatusOK, "text/event-stream", streamBody("end_turn", "null", "uno", "dos", "tres"))
	disconnected := errors.New("client disconnected")
	calls := 0

	err := f.client().Answer(context.Background(), sampleDigest(), question("Hola"), func(string) error {
		calls++
		return disconnected
	})

	if !errors.Is(err, disconnected) {
		t.Fatalf("got %v", err)
	}
	if calls != 1 {
		t.Errorf("emit called %d times after failing", calls)
	}
}

func TestAnswerTranslatesStopReasons(t *testing.T) {
	cases := map[string]struct {
		body string
		want error
	}{
		"refusal":    {streamBody("refusal", `{"type":"refusal","category":"cyber","explanation":"declined"}`, "Parcial"), ErrRefused},
		"max tokens": {streamBody("max_tokens", "null", "Parcial"), ErrTruncated},
		"tool use":   {streamBody("tool_use", "null", "Parcial"), ErrInvalidResponse},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFake(t, http.StatusOK, "text/event-stream", test.body)
			var deltas []string

			err := f.client().Answer(context.Background(), sampleDigest(), question("Hola"), collect(&deltas))

			if !errors.Is(err, test.want) {
				t.Fatalf("got %v, want %v", err, test.want)
			}
			if len(deltas) != 1 {
				t.Errorf("the partial text was emitted before the stop: %q", deltas)
			}
		})
	}
}

func TestAnswerTranslatesHTTPErrors(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusTooManyRequests, http.StatusInternalServerError} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			f := newFake(t, status, "application/json", `{"type":"error","error":{"type":"api_error","message":"boom"}}`)
			var deltas []string

			err := f.client().Answer(context.Background(), sampleDigest(), question("Hola"), collect(&deltas))

			var apiError *sdk.Error
			if !errors.As(err, &apiError) || apiError.StatusCode != status {
				t.Fatalf("got %v", err)
			}
			if len(deltas) != 0 {
				t.Errorf("deltas %q", deltas)
			}
		})
	}
}

func TestAnswerReportsStreamErrorEvents(t *testing.T) {
	body := streamBody("end_turn", "null", "Parcial")
	body = body[:strings.Index(body, "event: content_block_stop")] +
		event("error", `{"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}`)
	f := newFake(t, http.StatusOK, "text/event-stream", body)
	var deltas []string

	err := f.client().Answer(context.Background(), sampleDigest(), question("Hola"), collect(&deltas))

	if err == nil || !strings.Contains(err.Error(), "Overloaded") {
		t.Fatalf("got %v", err)
	}
}

func TestAnswerRejectsInvalidConversations(t *testing.T) {
	cases := map[string][]domain.ChatMessage{
		"empty":          nil,
		"unknown role":   {{Role: "system", Content: "x"}},
		"ends with bot":  {{Role: domain.ChatRoleUser, Content: "x"}, {Role: domain.ChatRoleAssistant, Content: "y"}},
		"only assistant": {{Role: domain.ChatRoleAssistant, Content: "y"}},
	}
	for name, conversation := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFake(t, http.StatusOK, "text/event-stream", streamBody("end_turn", "null", "x"))

			err := f.client().Answer(context.Background(), sampleDigest(), conversation, collect(new([]string)))

			if !errors.Is(err, ErrInvalidInput) || len(f.requests) != 0 {
				t.Fatalf("err=%v requests=%d", err, len(f.requests))
			}
		})
	}
}

func TestAnswerHonorsCancellation(t *testing.T) {
	f := newFake(t, http.StatusOK, "text/event-stream", streamBody("end_turn", "null", "x"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := f.client().Answer(ctx, sampleDigest(), question("Hola"), collect(new([]string)))

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}

func TestDigestTextDescribesTheWholeProject(t *testing.T) {
	text := digestText(sampleDigest())

	for _, want := range []string{
		"Nombre: Spot de verano", "Cliente: Acme", "Estado: en revisión",
		"# Versión 1", "Estado: lista", "Duración: 02:05",
		"Decisión del cliente: pidió cambios (Ana, 2026-12-01)",
		"- #11 [v1 · 00:05] Ana: Cambiar el logo (dibujo: flecha desde (0.50, 0.50) hasta (0.60, 0.60))",
		"- #12 [v1 · 01:00] Luis: Se ve genial (sin cambio pedido)",
		"- [v1 · 01:23]–01:26 Bienvenidos a nuestro verano",
		"# Versión 2", "Decisión del cliente: pendiente", "(sin voz)", "(ninguno)",
		"# Versión 3", "Estado: fallida", "Motivo del fallo: El video dura más de 10 minutos",
		"# Tareas",
		"- [v1 · 00:05] Cambiar el logo — cerrada; generada en la ronda de la v1; comentarios #11; veredicto de la IA en la v2: resuelta (El logo ahora es azul.); el cliente la cerró (Ana)",
		"- [v1 · 01:00] Subir la música — abierta; generada en la ronda de la v1; arrastrada de una ronda anterior; comentarios #11, #12; verificación en la v2 pendiente",
		"- [v2 · 00:01] Acortar la intro — abierta; generada en la ronda de la v2; sin verificación",
		"- [v2 · 01:30] Revisar el final — abierta; generada en la ronda de la v2; verificación en la v2 fallida",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("digest misses %q\n%s", want, text)
		}
	}
}

func TestDigestTextCoversEmptyAndApprovedProjects(t *testing.T) {
	empty := digestText(domain.ProjectDigest{Project: sampleProject(), Status: domain.ProjectStatusNoVersions})
	if !strings.Contains(empty, "todavía no tiene versiones") || !strings.Contains(empty, "(ninguna)") {
		t.Errorf("empty digest:\n%s", empty)
	}

	version := sampleVersion(1, 1)
	version.Decision = domain.DecisionApproved
	approved := digestText(domain.ProjectDigest{
		Project:  sampleProject(),
		Status:   domain.ProjectStatus("custom"),
		Versions: []domain.VersionDigest{{Version: version}},
	})
	if !strings.Contains(approved, "Decisión del cliente: aprobó\n") || !strings.Contains(approved, "Estado: custom") {
		t.Errorf("approved digest:\n%s", approved)
	}
}

func TestFormatHelpers(t *testing.T) {
	if got := clock(3723000); got != "62:03" {
		t.Errorf("clock %s", got)
	}
	if got := clock(-5); got != "00:00" {
		t.Errorf("negative clock %s", got)
	}
	if got := frameMs(30, domain.FrameRate{Num: 30000, Den: 1001}); got != 1001 {
		t.Errorf("frame ms %d", got)
	}
	if got := frameMs(30, domain.FrameRate{}); got != 0 {
		t.Errorf("frame ms without rate %d", got)
	}
	if got := describeStroke(domain.Stroke{Tool: domain.DrawingToolPen}); got != "" {
		t.Errorf("empty stroke %q", got)
	}
	if got := describeDrawing([]domain.Stroke{{Tool: domain.DrawingToolRect}}); got != "ninguno" {
		t.Errorf("drawing %q", got)
	}
}
