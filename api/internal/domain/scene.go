package domain

import (
	"slices"
	"time"
)

const (
	SceneChangeThreshold            = 0.01
	SceneMinGapMs             int64 = 10000
	SceneFrameDelayMs         int64 = 500
	SceneFrameTailMs          int64 = 200
	SceneLimit                      = 120
	SceneDescriptionMaxLength       = 600
	SceneVisibleTextMaxLength       = 4000
	SceneBatchSize                  = 8
)

var ErrSceneNotFound = notFound("No encontramos esta escena.").WithCode("scene_not_found")

type SceneScore struct {
	AtMs  int64
	Score float64
}

type SceneDraft struct {
	StartMs int64
	FrameMs int64
	Score   float64
}

type Scene struct {
	ID          int64
	MeetingID   int64
	StartMs     int64
	FrameMs     int64
	ChangeScore float64
	Description *string
	VisibleText *string
	DescribedAt *time.Time
}

type SceneDescription struct {
	SceneID     int64
	Description string
	VisibleText string
}

func frameAfter(changeMs, durationMs int64) int64 {
	frame := changeMs + SceneFrameDelayMs
	if limit := durationMs - SceneFrameTailMs; frame > limit {
		frame = max(limit, changeMs)
	}
	return frame
}

func PickScenes(scores []SceneScore, durationMs int64) []SceneDraft {
	drafts := []SceneDraft{{StartMs: 0, FrameMs: frameAfter(0, durationMs)}}
	for _, score := range scores {
		if score.AtMs <= 0 || score.Score < SceneChangeThreshold {
			continue
		}
		current := &drafts[len(drafts)-1]
		if score.AtMs-current.StartMs >= SceneMinGapMs {
			drafts = append(drafts, SceneDraft{StartMs: score.AtMs, FrameMs: frameAfter(score.AtMs, durationMs), Score: score.Score})
			continue
		}
		current.FrameMs = frameAfter(score.AtMs, durationMs)
	}
	if len(drafts) <= SceneLimit {
		return drafts
	}
	rest := slices.Clone(drafts[1:])
	slices.SortStableFunc(rest, func(a, b SceneDraft) int {
		switch {
		case a.Score > b.Score:
			return -1
		case a.Score < b.Score:
			return 1
		}
		return 0
	})
	kept := append([]SceneDraft{drafts[0]}, rest[:SceneLimit-1]...)
	slices.SortFunc(kept, func(a, b SceneDraft) int { return int(a.StartMs - b.StartMs) })
	return kept
}

func (s Scene) Described() bool {
	return s.Description != nil
}

func (s Scene) SearchText() string {
	var description, visible string
	if s.Description != nil {
		description = *s.Description
	}
	if s.VisibleText != nil {
		visible = *s.VisibleText
	}
	return singleSpaced(description + " " + visible)
}

func SceneAt(scenes []Scene, atMs int64) (Scene, bool) {
	var found Scene
	ok := false
	for _, scene := range scenes {
		if scene.StartMs <= atMs && (!ok || scene.StartMs >= found.StartMs) {
			found, ok = scene, true
		}
	}
	return found, ok
}

func ValidateDescriptions(requested []int64, got []SceneDescription) ([]SceneDescription, error) {
	byID := make(map[int64]SceneDescription, len(got))
	for _, item := range got {
		description := cleanText(item.Description)
		visible := cleanText(item.VisibleText)
		if description == "" || textLength(description) > SceneDescriptionMaxLength || textLength(visible) > SceneVisibleTextMaxLength {
			return nil, ErrAIInvalidResponse
		}
		if !slices.Contains(requested, item.SceneID) {
			continue
		}
		if _, duplicate := byID[item.SceneID]; duplicate {
			return nil, ErrAIInvalidResponse
		}
		byID[item.SceneID] = SceneDescription{SceneID: item.SceneID, Description: description, VisibleText: visible}
	}
	valid := make([]SceneDescription, 0, len(requested))
	for _, id := range requested {
		item, found := byID[id]
		if !found {
			return nil, ErrAIInvalidResponse
		}
		valid = append(valid, item)
	}
	return valid, nil
}
