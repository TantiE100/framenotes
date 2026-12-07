package domain

import (
	"reflect"
	"strings"
	"testing"
)

func TestPickScenes(t *testing.T) {
	scores := []SceneScore{
		{0, 0}, {500, 0.000003}, {15000, 0.15}, {16000, 0.003}, {30000, 0.15},
		{33000, 0.04}, {33500, 0.0099}, {50000, 0.15},
	}
	got := PickScenes(scores, 70000)
	want := []SceneDraft{
		{StartMs: 0, FrameMs: 500},
		{StartMs: 15000, FrameMs: 15500, Score: 0.15},
		{StartMs: 30000, FrameMs: 33500, Score: 0.15},
		{StartMs: 50000, FrameMs: 50500, Score: 0.15},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %+v\ngot      %+v", want, got)
	}
}

func TestPickScenesThresholdAndGapBoundaries(t *testing.T) {
	cases := []struct {
		name   string
		scores []SceneScore
		scenes int
	}{
		{"score at the threshold is a change", []SceneScore{{20000, 0.01}}, 2},
		{"score just below is not", []SceneScore{{20000, 0.0099}}, 1},
		{"change exactly ten seconds after the start opens a scene", []SceneScore{{10000, 0.5}}, 2},
		{"change one millisecond closer does not", []SceneScore{{9999, 0.5}}, 1},
		{"the first sample cannot open a scene", []SceneScore{{0, 0.9}}, 1},
		{"a fixed camera produces one scene", []SceneScore{{500, 0.0004}, {1000, 0.0003}}, 1},
		{"no scores", nil, 1},
	}
	for _, c := range cases {
		if got := PickScenes(c.scores, 60000); len(got) != c.scenes {
			t.Errorf("%s: expected %d scenes, got %+v", c.name, c.scenes, got)
		}
	}
}

func TestPickScenesFrameStaysInsideTheVideo(t *testing.T) {
	got := PickScenes([]SceneScore{{19900, 0.5}}, 20000)
	if got[1].FrameMs != 19900 {
		t.Fatalf("a frame near the end stays at the change: %+v", got)
	}
	got = PickScenes(nil, 100)
	if got[0].FrameMs != 0 {
		t.Fatalf("a very short video takes the first frame: %+v", got)
	}
	got = PickScenes([]SceneScore{{12000, 0.5}}, 14000)
	if got[1].FrameMs != 12500 {
		t.Fatalf("%+v", got)
	}
}

func TestPickScenesLimitKeepsTheFirstAndTheStrongest(t *testing.T) {
	var scores []SceneScore
	for index := int64(1); index <= 150; index++ {
		scores = append(scores, SceneScore{AtMs: index * 10000, Score: 0.02 + float64(index)/1000})
	}
	got := PickScenes(scores, 2000000)
	if len(got) != SceneLimit {
		t.Fatalf("expected %d scenes, got %d", SceneLimit, len(got))
	}
	if got[0].StartMs != 0 {
		t.Fatal("the first scene always stays")
	}
	for index := 1; index < len(got); index++ {
		if got[index].StartMs <= got[index-1].StartMs {
			t.Fatal("scenes come in time order")
		}
	}
	if got[1].StartMs != 32*10000 || got[len(got)-1].StartMs != 150*10000 {
		t.Fatalf("the 119 strongest changes stay: first %d last %d", got[1].StartMs, got[len(got)-1].StartMs)
	}
	exact := PickScenes(scores[:SceneLimit-1], 2000000)
	if len(exact) != SceneLimit {
		t.Fatalf("exactly the limit is kept whole: %d", len(exact))
	}
}

func TestSceneHelpers(t *testing.T) {
	description, visible := "Diapositiva", "Ventas\n+12 por ciento"
	scene := Scene{Description: &description, VisibleText: &visible}
	if !scene.Described() || scene.SearchText() != "Diapositiva Ventas +12 por ciento" {
		t.Fatalf("%q", scene.SearchText())
	}
	if (Scene{}).Described() || (Scene{}).SearchText() != "" {
		t.Fatal("an undescribed scene has no text")
	}
	scenes := []Scene{{ID: 1, StartMs: 0}, {ID: 2, StartMs: 15000}, {ID: 3, StartMs: 30000}}
	if found, ok := SceneAt(scenes, 20000); !ok || found.ID != 2 {
		t.Fatalf("%+v", found)
	}
	if found, ok := SceneAt(scenes, 15000); !ok || found.ID != 2 {
		t.Fatal("a scene starts exactly at its start")
	}
	if _, ok := SceneAt(nil, 5); ok {
		t.Fatal("no scenes, no scene")
	}
	if _, ok := SceneAt([]Scene{{ID: 9, StartMs: 100}}, 50); ok {
		t.Fatal("no scene before the first one")
	}
}

func TestValidateDescriptions(t *testing.T) {
	ok := func(id int64) SceneDescription {
		return SceneDescription{SceneID: id, Description: " Una diapositiva ", VisibleText: " Ventas "}
	}
	got, err := ValidateDescriptions([]int64{1, 2}, []SceneDescription{ok(2), ok(1), ok(99)})
	if err != nil || len(got) != 2 || got[0].SceneID != 1 || got[0].Description != "Una diapositiva" || got[0].VisibleText != "Ventas" {
		t.Fatalf("%+v %v", got, err)
	}
	cases := map[string][]SceneDescription{
		"missing one":           {ok(1)},
		"duplicated":            {ok(1), ok(1), ok(2)},
		"empty description":     {{SceneID: 1, Description: " "}, ok(2)},
		"description too long":  {{SceneID: 1, Description: strings.Repeat("a", 601)}, ok(2)},
		"visible text too long": {{SceneID: 1, Description: "a", VisibleText: strings.Repeat("a", 4001)}, ok(2)},
	}
	for name, descriptions := range cases {
		if _, err := ValidateDescriptions([]int64{1, 2}, descriptions); err != ErrAIInvalidResponse {
			t.Errorf("%s: expected an invalid response, got %v", name, err)
		}
	}
	limits := []SceneDescription{{SceneID: 1, Description: strings.Repeat("a", 600), VisibleText: strings.Repeat("b", 4000)}}
	if _, err := ValidateDescriptions([]int64{1}, limits); err != nil {
		t.Fatalf("the limits themselves fit: %v", err)
	}
}
