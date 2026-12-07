package domain

import (
	"strings"
	"testing"
)

func i64(value int64) *int64 { return &value }

func notesContext() NotesContext {
	return NotesContext{
		SegmentStarts: map[int64]int64{301: 0, 302: 13000, 303: 26000, 304: 26000},
		SceneIDs:      map[int64]bool{31: true},
		SpeakerIDs:    map[int64]bool{21: true, 22: true},
		Dismissed:     map[int64][]string{22: {"jorge"}},
	}
}

func baseDraft() NotesDraft {
	return NotesDraft{
		Summary:     "{{speaker:21}} presentó los resultados.",
		Chapters:    []ChapterDraft{{Title: "Resultados", Summary: "Ventas al alza.", SegmentID: 302, SceneID: i64(31)}},
		Decisions:   []DecisionDraft{{Text: "Mover la campaña a enero.", SegmentID: i64(303)}},
		Tasks:       []TaskDraft{{Text: "Preparar el calendario.", OwnerSpeakerID: i64(22), DueOn: "2026-12-11", DueText: "para el viernes", SegmentID: i64(303)}},
		Suggestions: []SuggestionDraft{{SpeakerID: 21, Name: "Lucía", SegmentID: 301}},
		Questions:   []string{"¿Qué cifra se mostró?"},
	}
}

func TestValidateNotesAcceptsAGoodAnswer(t *testing.T) {
	notes, discards, err := ValidateNotes(baseDraft(), notesContext())
	if err != nil || len(discards) != 0 {
		t.Fatalf("%v %+v", err, discards)
	}
	if notes.Chapters[0].Position != 1 || notes.Chapters[0].StartMs != 13000 || notes.Chapters[0].SceneID == nil {
		t.Fatalf("chapter %+v", notes.Chapters[0])
	}
	task := notes.Tasks[0]
	if task.OwnerSpeakerID == nil || *task.OwnerSpeakerID != 22 || task.DueOn == nil || task.DueOn.Format("2006-01-02") != "2026-12-11" || task.DueText != "para el viernes" {
		t.Fatalf("task %+v", task)
	}
	if notes.Suggestions[0].AtMs != 0 || notes.Suggestions[0].Status != SuggestionStatusPending || len(notes.Questions) != 1 {
		t.Fatalf("%+v", notes)
	}
}

func TestValidateNotesFatalSizes(t *testing.T) {
	repeat := func(n int) string { return strings.Repeat("a", n) }
	mutations := map[string]func(*NotesDraft){
		"empty summary":           func(d *NotesDraft) { d.Summary = " " },
		"summary too long":        func(d *NotesDraft) { d.Summary = repeat(1501) },
		"summary unknown speaker": func(d *NotesDraft) { d.Summary = "{{speaker:99}} habló" },
		"chapter title too long":  func(d *NotesDraft) { d.Chapters[0].Title = repeat(81) },
		"chapter title empty":     func(d *NotesDraft) { d.Chapters[0].Title = "" },
		"chapter summary long":    func(d *NotesDraft) { d.Chapters[0].Summary = repeat(301) },
		"too many chapters": func(d *NotesDraft) {
			d.Chapters = make([]ChapterDraft, 21)
		},
		"decision too long": func(d *NotesDraft) { d.Decisions[0].Text = repeat(301) },
		"too many decisions": func(d *NotesDraft) {
			d.Decisions = make([]DecisionDraft, 31)
		},
		"task too long":     func(d *NotesDraft) { d.Tasks[0].Text = repeat(201) },
		"owner too long":    func(d *NotesDraft) { d.Tasks[0].OwnerName = repeat(61) },
		"due text too long": func(d *NotesDraft) { d.Tasks[0].DueText = repeat(61) },
		"too many tasks": func(d *NotesDraft) {
			d.Tasks = make([]TaskDraft, 31)
		},
		"suggestion name too long": func(d *NotesDraft) { d.Suggestions[0].Name = repeat(61) },
		"question too long":        func(d *NotesDraft) { d.Questions[0] = repeat(121) },
		"empty question":           func(d *NotesDraft) { d.Questions[0] = " " },
		"four questions":           func(d *NotesDraft) { d.Questions = []string{"a", "b", "c", "d"} },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			draft := baseDraft()
			mutate(&draft)
			if _, _, err := ValidateNotes(draft, notesContext()); err != ErrAIInvalidResponse {
				t.Fatalf("expected an invalid response, got %v", err)
			}
		})
	}
}

func TestValidateNotesLimitsFitExactly(t *testing.T) {
	draft := baseDraft()
	draft.Summary = strings.Repeat("a", 1500)
	draft.Chapters = nil
	for index := 0; index < 20; index++ {
		draft.Chapters = append(draft.Chapters, ChapterDraft{Title: strings.Repeat("t", 80), Summary: strings.Repeat("s", 300), SegmentID: 301 + int64(index%4)})
	}
	draft.Decisions = nil
	for index := 0; index < 30; index++ {
		draft.Decisions = append(draft.Decisions, DecisionDraft{Text: strings.Repeat("d", 300), SegmentID: i64(301)})
	}
	draft.Tasks = nil
	for index := 0; index < 30; index++ {
		draft.Tasks = append(draft.Tasks, TaskDraft{Text: strings.Repeat("t", 200), OwnerName: strings.Repeat("o", 60), DueText: strings.Repeat("v", 60), SegmentID: i64(301)})
	}
	draft.Suggestions = []SuggestionDraft{{SpeakerID: 21, Name: strings.Repeat("n", 60), SegmentID: 301}}
	draft.Questions = []string{strings.Repeat("q", 120), "b", "c"}
	notes, _, err := ValidateNotes(draft, notesContext())
	if err != nil || len(notes.Decisions) != 30 || len(notes.Tasks) != 30 || len(notes.Questions) != 3 {
		t.Fatalf("%v %d %d", err, len(notes.Decisions), len(notes.Tasks))
	}
}

func TestValidateNotesDiscardsWhatHasNoBacking(t *testing.T) {
	draft := baseDraft()
	draft.Chapters = []ChapterDraft{
		{Title: "Sin fragmento", Summary: "x", SegmentID: 999},
		{Title: "Con hablante inventado", Summary: "{{speaker:99}}", SegmentID: 302},
		{Title: "Tarde", Summary: "x", SegmentID: 303},
		{Title: "Temprano", Summary: "x", SegmentID: 301, SceneID: i64(77)},
		{Title: "Mismo inicio", Summary: "x", SegmentID: 304},
	}
	draft.Decisions = []DecisionDraft{
		{Text: "Sin respaldo", SegmentID: i64(999), SceneID: i64(77)},
		{Text: "Sin nada"},
		{Text: "Solo escena", SceneID: i64(31)},
		{Text: "{{speaker:99}} decidió", SegmentID: i64(301)},
	}
	draft.Tasks = []TaskDraft{
		{Text: "Sin respaldo", SegmentID: i64(999)},
		{Text: "Dueño inventado", OwnerSpeakerID: i64(99), OwnerName: "Pedro", DueOn: "2026-13-45", SegmentID: i64(301)},
		{Text: "Dueño con nombre y hablante", OwnerSpeakerID: i64(21), OwnerName: "Otro", SegmentID: i64(301)},
		{Text: "{{speaker:99}} hace algo", SegmentID: i64(301)},
	}
	draft.Suggestions = []SuggestionDraft{
		{SpeakerID: 99, Name: "Ana", SegmentID: 301},
		{SpeakerID: 21, Name: "Ana", SegmentID: 999},
		{SpeakerID: 22, Name: "  JORGE ", SegmentID: 302},
		{SpeakerID: 21, Name: " ", SegmentID: 301},
		{SpeakerID: 21, Name: "Lucía", SegmentID: 301},
		{SpeakerID: 21, Name: "lucia", SegmentID: 301},
		{SpeakerID: 22, Name: "Martín", SegmentID: 302},
	}
	notes, discards, err := ValidateNotes(draft, notesContext())
	if err != nil {
		t.Fatal(err)
	}
	if len(notes.Chapters) != 2 || notes.Chapters[0].Title != "Temprano" || notes.Chapters[1].Title != "Tarde" || notes.Chapters[0].SceneID != nil {
		t.Fatalf("chapters %+v", notes.Chapters)
	}
	if notes.Chapters[0].Position != 1 || notes.Chapters[1].Position != 2 {
		t.Fatal("positions follow the order")
	}
	if len(notes.Decisions) != 1 || notes.Decisions[0].Text != "Solo escena" || notes.Decisions[0].SegmentID != nil {
		t.Fatalf("decisions %+v", notes.Decisions)
	}
	if len(notes.Tasks) != 2 || notes.Tasks[0].OwnerSpeakerID != nil || notes.Tasks[0].OwnerName != "Pedro" || notes.Tasks[0].DueOn != nil {
		t.Fatalf("tasks %+v", notes.Tasks)
	}
	if notes.Tasks[1].OwnerSpeakerID == nil || notes.Tasks[1].OwnerName != "" {
		t.Fatalf("a speaker owner replaces the name: %+v", notes.Tasks[1])
	}
	if len(notes.Suggestions) != 2 || notes.Suggestions[0].Name != "Lucía" || notes.Suggestions[1].Name != "Martín" {
		t.Fatalf("suggestions %+v", notes.Suggestions)
	}
	if len(discards) != 3+1+1+1+3+4 {
		t.Fatalf("%d discards: %+v", len(discards), discards)
	}
}

func TestOwnerAndTaskSelection(t *testing.T) {
	speakers := map[int64]Speaker{1: {ID: 1, Name: "Martín", Number: 1}, 2: {ID: 2, Number: 2}}
	if owner := OwnerOf(Task{OwnerSpeakerID: i64(1)}, speakers); owner == nil || owner.Key != "name:martin" || owner.Label != "Martín" || *owner.SpeakerID != 1 {
		t.Fatalf("%+v", owner)
	}
	if owner := OwnerOf(Task{OwnerSpeakerID: i64(2)}, speakers); owner == nil || owner.Key != "speaker:2" || owner.Label != "Hablante 2" {
		t.Fatalf("%+v", owner)
	}
	if owner := OwnerOf(Task{OwnerName: "MARTÍN"}, speakers); owner == nil || owner.Key != "name:martin" || owner.SpeakerID != nil {
		t.Fatalf("%+v", owner)
	}
	if OwnerOf(Task{OwnerSpeakerID: i64(9)}, speakers) != nil || OwnerOf(Task{}, speakers) != nil {
		t.Fatal("an unknown speaker and no owner give no owner")
	}
	if ValidateOwnerKey(strings.Repeat("a", 80)) != nil || ValidateOwnerKey(strings.Repeat("a", 81)) != ErrOwnerKeyTooLong {
		t.Fatal("owner key limit")
	}
	if !TaskStatusOpen.Valid() || !TaskStatusDone.Valid() || TaskStatus("x").Valid() {
		t.Fatal("status")
	}
}
