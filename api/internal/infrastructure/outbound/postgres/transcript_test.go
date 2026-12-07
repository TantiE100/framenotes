package postgres_test

import (
	"context"
	"reflect"
	"testing"

	"framenotes/api/internal/domain"
)

func TestReplaceSwapsTheWholeTranscript(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	project := s.project(t)
	version, other := s.readyVersion(t, project.ID, 1), s.readyVersion(t, project.ID, 2)
	first := []domain.TranscriptSegment{{StartMs: 2000, EndMs: 3000, Text: "segundo"}, {StartMs: 0, EndMs: 2000, Text: "primero"}}
	if err := s.transcripts.Replace(ctx, version.ID, first); err != nil {
		t.Fatal(err)
	}
	if err := s.transcripts.Replace(ctx, other.ID, []domain.TranscriptSegment{{StartMs: 0, EndMs: 500, Text: "ajeno"}}); err != nil {
		t.Fatal(err)
	}
	listed, err := s.transcripts.ListByVersion(ctx, version.ID)
	if err != nil || !reflect.DeepEqual(listed, []domain.TranscriptSegment{first[1], first[0]}) {
		t.Fatalf("ordered by start: %+v %v", listed, err)
	}
	second := []domain.TranscriptSegment{{StartMs: 100, EndMs: 900, Text: "nuevo"}}
	if err := s.transcripts.Replace(ctx, version.ID, second); err != nil {
		t.Fatal(err)
	}
	listed, _ = s.transcripts.ListByVersion(ctx, version.ID)
	if !reflect.DeepEqual(listed, second) {
		t.Fatalf("the old segments are gone: %+v", listed)
	}
	untouched, _ := s.transcripts.ListByVersion(ctx, other.ID)
	if len(untouched) != 1 {
		t.Fatalf("another version keeps its own: %+v", untouched)
	}
	if err := s.transcripts.Replace(ctx, version.ID, nil); err != nil {
		t.Fatal(err)
	}
	if listed, _ = s.transcripts.ListByVersion(ctx, version.ID); len(listed) != 0 {
		t.Fatalf("an empty replacement clears: %+v", listed)
	}
}

func TestTranscriptOperationsReportDatabaseFailures(t *testing.T) {
	s := newStore(t)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.transcripts.ListByVersion(cancelled, 1); err == nil {
		t.Fatal("list")
	}
	if err := s.transcripts.Replace(cancelled, 1, nil); err == nil {
		t.Fatal("replace")
	}
	if err := s.transcripts.Replace(context.Background(), 9999, []domain.TranscriptSegment{{Text: "x"}}); err == nil {
		t.Fatal("a segment needs a version")
	}
}
