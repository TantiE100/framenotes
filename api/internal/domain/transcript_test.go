package domain

import (
	"reflect"
	"testing"
)

func TestCleanSegments(t *testing.T) {
	segments := []TranscriptSegment{
		{StartMs: 0, EndMs: 1000, Text: "  hola  "},
		{StartMs: 1000, EndMs: 2000, Text: "   "},
		{StartMs: -500, EndMs: 800, Text: "antes"},
		{StartMs: 9000, EndMs: 12000, Text: "final"},
		{StartMs: 10000, EndMs: 11000, Text: "fuera"},
		{StartMs: 3000, EndMs: 3000, Text: "vacío"},
		{StartMs: 4000, EndMs: 3000, Text: "al revés"},
	}
	want := []TranscriptSegment{
		{StartMs: 0, EndMs: 1000, Text: "hola"},
		{StartMs: 0, EndMs: 800, Text: "antes"},
		{StartMs: 9000, EndMs: 10000, Text: "final"},
	}
	if got := CleanSegments(segments, 10000); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestSegmentsAroundUsesAFiveSecondWindowOnBothSides(t *testing.T) {
	segments := []TranscriptSegment{
		{StartMs: 0, EndMs: 4999, Text: "ends just before"},
		{StartMs: 0, EndMs: 5000, Text: "touches the start"},
		{StartMs: 0, EndMs: 5001, Text: "enters the window"},
		{StartMs: 14999, EndMs: 16000, Text: "starts inside"},
		{StartMs: 15000, EndMs: 16000, Text: "starts at the end"},
	}
	got := SegmentsAround(segments, 10000)
	if len(got) != 2 || got[0].Text != "enters the window" || got[1].Text != "starts inside" {
		t.Fatalf("got %+v", got)
	}
	if SegmentsAround(nil, 0) != nil {
		t.Fatal("nothing around nothing")
	}
}
