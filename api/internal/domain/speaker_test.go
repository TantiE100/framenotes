package domain

import (
	"strings"
	"testing"
)

func TestSpeakerLabel(t *testing.T) {
	if (Speaker{Number: 2}).Label() != "Hablante 2" || (Speaker{Number: 2, Name: "Ana"}).Label() != "Ana" {
		t.Fatal("label")
	}
	labels := SpeakerLabels([]Speaker{{ID: 5, Number: 1}, {ID: 6, Number: 2, Name: "Luis"}})
	if labels[5] != "Hablante 1" || labels[6] != "Luis" {
		t.Fatalf("%v", labels)
	}
	if NextSpeakerNumber(nil) != 1 || NextSpeakerNumber([]Speaker{{Number: 1}, {Number: 4}}) != 5 {
		t.Fatal("next number")
	}
}

func TestNormalizeSpeakerName(t *testing.T) {
	if got, err := NormalizeSpeakerName("  Lucía   Rivas "); err != nil || got != "Lucía Rivas" {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := NormalizeSpeakerName(" "); err != ErrSpeakerNameRequired {
		t.Fatal("empty")
	}
	if _, err := NormalizeSpeakerName("a\x00"); err != ErrSpeakerNameMalformed {
		t.Fatal("control")
	}
	if _, err := NormalizeSpeakerName(strings.Repeat("a", 60)); err != nil {
		t.Fatal("60 fit")
	}
	if _, err := NormalizeSpeakerName(strings.Repeat("a", 61)); err != ErrSpeakerNameTooLong {
		t.Fatal("61 do not fit")
	}
}

func TestMarkers(t *testing.T) {
	text := "{{speaker:21}} acordó con {{speaker:22}} y {{speaker:99}}."
	if got := MarkerIDs(text); len(got) != 3 || got[0] != 21 {
		t.Fatalf("%v", got)
	}
	if !MarkersKnown(text, map[int64]bool{21: true, 22: true, 99: true}) || MarkersKnown(text, map[int64]bool{21: true}) {
		t.Fatal("known markers")
	}
	if !MarkersKnown("sin marcadores", nil) {
		t.Fatal("no markers is fine")
	}
	got := RenderMarkers(text, map[int64]string{21: "Lucía", 22: "Martín"})
	if got != "Lucía acordó con Martín y {{speaker:99}}." {
		t.Fatalf("%q", got)
	}
	if SpeakerMarker(7) != "{{speaker:7}}" {
		t.Fatal("marker")
	}
	if MarkerIDs("{{speaker:99999999999999999999}}") != nil {
		t.Fatal("an id that does not fit is ignored")
	}
	if RenderMarkers("{{speaker:99999999999999999999}}", nil) != "{{speaker:99999999999999999999}}" {
		t.Fatal("an unparsable marker is kept")
	}
}

func TestJobs(t *testing.T) {
	if StepJob(StepDiarize, 4) != (Job{Kind: JobKindDiarize, ID: 4}) || ClipJob(9) != (Job{Kind: JobKindRenderClip, ID: 9}) {
		t.Fatal("jobs")
	}
}
