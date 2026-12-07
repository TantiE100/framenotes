package anthropic

import (
	"context"
	"fmt"
	"sort"
	"strings"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"

	"framenotes/api/internal/domain"
)

const notesSystem = `Redactas las notas de una reunión a partir de su transcripción y de las escenas que se mostraron en pantalla. Todo en español.
- Para nombrar a un hablante escribe exactamente su marcador, por ejemplo {{speaker:21}}; nunca escribas «Hablante 1».
- summary: de 3 a 6 oraciones con lo importante, incluido lo que solo se vio en pantalla.
- chapters: tramos por tema, en orden; cada uno con segment_id del fragmento donde empieza y scene_id de la escena que mejor lo ilustra o null.
- decisions: lo que quedó acordado. tasks: lo que alguien tiene que hacer, con owner_speaker_id si es un hablante, o owner_name si es otra persona nombrada, o ambos null; due_on solo si la fecha se puede ubicar en el calendario desde la fecha de la reunión, y due_text con las palabras dichas.
- Cada capítulo, decisión y tarea cita su respaldo: segment_id de un fragmento [sN] o scene_id de una escena [eN] que existan. Si no hubo decisiones o tareas, devuelve la lista vacía; no inventes.
- speaker_suggestions: solo cuando alguien dice su propio nombre o lo nombran de forma inequívoca, con el fragmento que lo muestra.
- suggested_questions: tres preguntas cortas que alguien haría sobre esta reunión.`

var notesSchema = object([]string{"summary", "chapters", "decisions", "tasks", "speaker_suggestions", "suggested_questions"}, map[string]any{
	"summary":   text,
	"chapters":  array(object([]string{"title", "summary", "segment_id", "scene_id"}, map[string]any{"title": text, "summary": text, "segment_id": integer, "scene_id": nullable("integer")})),
	"decisions": array(object([]string{"text", "segment_id", "scene_id"}, map[string]any{"text": text, "segment_id": nullable("integer"), "scene_id": nullable("integer")})),
	"tasks": array(object([]string{"text", "owner_speaker_id", "owner_name", "due_on", "due_text", "segment_id", "scene_id"}, map[string]any{
		"text": text, "owner_speaker_id": nullable("integer"), "owner_name": nullable("string"),
		"due_on":   map[string]any{"anyOf": []any{map[string]any{"type": "string", "format": "date"}, map[string]any{"type": "null"}}},
		"due_text": nullable("string"), "segment_id": nullable("integer"), "scene_id": nullable("integer"),
	})),
	"speaker_suggestions": array(object([]string{"speaker_id", "name", "segment_id"}, map[string]any{"speaker_id": integer, "name": text, "segment_id": integer})),
	"suggested_questions": array(text),
})

type notesAnswer struct {
	Summary  string `json:"summary"`
	Chapters []struct {
		Title     string `json:"title"`
		Summary   string `json:"summary"`
		SegmentID int64  `json:"segment_id"`
		SceneID   *int64 `json:"scene_id"`
	} `json:"chapters"`
	Decisions []struct {
		Text      string `json:"text"`
		SegmentID *int64 `json:"segment_id"`
		SceneID   *int64 `json:"scene_id"`
	} `json:"decisions"`
	Tasks []struct {
		Text           string  `json:"text"`
		OwnerSpeakerID *int64  `json:"owner_speaker_id"`
		OwnerName      *string `json:"owner_name"`
		DueOn          *string `json:"due_on"`
		DueText        *string `json:"due_text"`
		SegmentID      *int64  `json:"segment_id"`
		SceneID        *int64  `json:"scene_id"`
	} `json:"tasks"`
	Suggestions []struct {
		SpeakerID int64  `json:"speaker_id"`
		Name      string `json:"name"`
		SegmentID int64  `json:"segment_id"`
	} `json:"speaker_suggestions"`
	Questions []string `json:"suggested_questions"`
}

func (c *Client) Write(ctx context.Context, input domain.NotesInput) (domain.NotesDraft, error) {
	prompt := renderDigest(input.Digest)
	if len(input.DoneTasks) > 0 {
		prompt += "\n# Tareas que ya se cumplieron en reuniones anteriores (no las repitas como tareas nuevas)\n"
		for _, task := range input.DoneTasks {
			prompt += "- " + task + "\n"
		}
	}
	if len(input.Dismissed) > 0 {
		prompt += "\n# Nombres que el usuario descartó para un hablante (no los sugieras de nuevo)\n"
		speakers := make([]int64, 0, len(input.Dismissed))
		for speaker := range input.Dismissed {
			speakers = append(speakers, speaker)
		}
		sort.Slice(speakers, func(a, b int) bool { return speakers[a] < speakers[b] })
		for _, speaker := range speakers {
			prompt += fmt.Sprintf("- %s: %s\n", domain.SpeakerMarker(speaker), strings.Join(input.Dismissed[speaker], ", "))
		}
	}
	raw, err := c.structured(ctx, notesLimits, notesSystem, []sdk.BetaContentBlockParamUnion{textBlock(prompt)}, notesSchema)
	if err != nil {
		return domain.NotesDraft{}, err
	}
	var answer notesAnswer
	if err := decode(raw, &answer); err != nil {
		return domain.NotesDraft{}, err
	}
	draft := domain.NotesDraft{Summary: answer.Summary, Questions: answer.Questions}
	for _, chapter := range answer.Chapters {
		draft.Chapters = append(draft.Chapters, domain.ChapterDraft{Title: chapter.Title, Summary: chapter.Summary, SegmentID: chapter.SegmentID, SceneID: chapter.SceneID})
	}
	for _, decision := range answer.Decisions {
		draft.Decisions = append(draft.Decisions, domain.DecisionDraft{Text: decision.Text, SegmentID: decision.SegmentID, SceneID: decision.SceneID})
	}
	for _, task := range answer.Tasks {
		draft.Tasks = append(draft.Tasks, domain.TaskDraft{
			Text: task.Text, OwnerSpeakerID: task.OwnerSpeakerID, OwnerName: valueOf(task.OwnerName),
			DueOn: valueOf(task.DueOn), DueText: valueOf(task.DueText), SegmentID: task.SegmentID, SceneID: task.SceneID,
		})
	}
	for _, suggestion := range answer.Suggestions {
		draft.Suggestions = append(draft.Suggestions, domain.SuggestionDraft{SpeakerID: suggestion.SpeakerID, Name: suggestion.Name, SegmentID: suggestion.SegmentID})
	}
	return draft, nil
}

func valueOf(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
