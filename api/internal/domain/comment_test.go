package domain

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func pts(coordinates ...float64) []Point {
	points := make([]Point, 0, len(coordinates)/2)
	for i := 0; i+1 < len(coordinates); i += 2 {
		points = append(points, Point{X: coordinates[i], Y: coordinates[i+1]})
	}
	return points
}

func TestValidateDrawing(t *testing.T) {
	manyPoints := make([]Point, DrawingMaxPoints+1)
	atPointLimit := make([]Point, DrawingMaxPoints)
	strokes := func(count int) []Stroke {
		list := make([]Stroke, count)
		for i := range list {
			list[i] = Stroke{Tool: DrawingToolPen, Points: pts(0.1, 0.2)}
		}
		return list
	}
	cases := []struct {
		name    string
		drawing []Stroke
		want    error
	}{
		{"no drawing", nil, nil},
		{"pen", []Stroke{{Tool: DrawingToolPen, Points: pts(0, 0, 0.5, 0.5, 1, 1)}}, nil},
		{"pen with one point", []Stroke{{Tool: DrawingToolPen, Points: pts(0.5, 0.5)}}, nil},
		{"pen without points", []Stroke{{Tool: DrawingToolPen}}, ErrDrawingPoints},
		{"rect", []Stroke{{Tool: DrawingToolRect, Points: pts(0.1, 0.1, 0.9, 0.9)}}, nil},
		{"rect with one point", []Stroke{{Tool: DrawingToolRect, Points: pts(0.1, 0.1)}}, ErrDrawingPoints},
		{"rect with three points", []Stroke{{Tool: DrawingToolRect, Points: pts(0, 0, 1, 1, 0.5, 0.5)}}, ErrDrawingPoints},
		{"arrow", []Stroke{{Tool: DrawingToolArrow, Points: pts(0.1, 0.1, 0.9, 0.9)}}, nil},
		{"arrow with three points", []Stroke{{Tool: DrawingToolArrow, Points: pts(0, 0, 1, 1, 0.5, 0.5)}}, ErrDrawingPoints},
		{"unknown tool", []Stroke{{Tool: "brush", Points: pts(0.5, 0.5)}}, ErrDrawingTool},
		{"x below zero", []Stroke{{Tool: DrawingToolPen, Points: pts(-0.001, 0.5)}}, ErrDrawingOutOfFrame},
		{"x above one", []Stroke{{Tool: DrawingToolPen, Points: pts(1.001, 0.5)}}, ErrDrawingOutOfFrame},
		{"y below zero", []Stroke{{Tool: DrawingToolPen, Points: pts(0.5, -0.001)}}, ErrDrawingOutOfFrame},
		{"y above one", []Stroke{{Tool: DrawingToolPen, Points: pts(0.5, 1.001)}}, ErrDrawingOutOfFrame},
		{"not a number", []Stroke{{Tool: DrawingToolPen, Points: []Point{{X: math.NaN(), Y: 0.5}}}}, ErrDrawingOutOfFrame},
		{"nan in y", []Stroke{{Tool: DrawingToolPen, Points: []Point{{X: 0.5, Y: math.NaN()}}}}, ErrDrawingOutOfFrame},
		{"infinite", []Stroke{{Tool: DrawingToolPen, Points: []Point{{X: math.Inf(1), Y: 0.5}}}}, ErrDrawingOutOfFrame},
		{"points at the limit", []Stroke{{Tool: DrawingToolPen, Points: atPointLimit}}, nil},
		{"points over the limit", []Stroke{{Tool: DrawingToolPen, Points: manyPoints}}, ErrDrawingTooManyPoints},
		{"strokes at the limit", strokes(DrawingMaxStrokes), nil},
		{"strokes over the limit", strokes(DrawingMaxStrokes + 1), ErrDrawingTooManyStrokes},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := ValidateDrawing(c.drawing); !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
		})
	}
}

func TestCommentDraftNormalize(t *testing.T) {
	version := readyVersion(1, 10000)
	valid := CommentDraft{Frame: 10, Author: " Lucía Rojas ", Body: "  Cambia la música  "}
	with := func(change func(*CommentDraft)) CommentDraft {
		draft := valid
		change(&draft)
		return draft
	}
	cases := []struct {
		name  string
		draft CommentDraft
		want  error
	}{
		{"valid", valid, nil},
		{"first frame", with(func(d *CommentDraft) { d.Frame = 0 }), nil},
		{"last frame", with(func(d *CommentDraft) { d.Frame = 299 }), nil},
		{"past the end", with(func(d *CommentDraft) { d.Frame = 300 }), ErrFrameOutOfRange},
		{"negative frame", with(func(d *CommentDraft) { d.Frame = -1 }), ErrFrameOutOfRange},
		{"blank author", with(func(d *CommentDraft) { d.Author = " " }), ErrReviewerNameRequired},
		{"blank body", with(func(d *CommentDraft) { d.Body = " \n " }), ErrCommentBodyRequired},
		{"drawing without text", with(func(d *CommentDraft) {
			d.Body = ""
			d.Drawing = []Stroke{{Tool: DrawingToolPen, Points: pts(0.5, 0.5)}}
		}), ErrCommentBodyRequired},
		{"body at the limit", with(func(d *CommentDraft) { d.Body = strings.Repeat("é", CommentBodyMaxLength) }), nil},
		{"body over the limit", with(func(d *CommentDraft) { d.Body = strings.Repeat("é", CommentBodyMaxLength+1) }), ErrCommentBodyTooLong},
		{"bad drawing", with(func(d *CommentDraft) { d.Drawing = []Stroke{{Tool: "x"}} }), ErrDrawingTool},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := c.draft.Normalize(version)
			if !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
			if err == nil && (got.Author != cleanText(c.draft.Author) || got.Body != cleanText(c.draft.Body) || got.Frame != c.draft.Frame) {
				t.Fatalf("not normalized: %+v", got)
			}
		})
	}
}

func TestCommentEditNormalize(t *testing.T) {
	cases := []struct {
		name string
		edit CommentEdit
		want error
	}{
		{"valid", CommentEdit{Body: " ok "}, nil},
		{"blank", CommentEdit{Body: ""}, ErrCommentBodyRequired},
		{"too long", CommentEdit{Body: strings.Repeat("a", CommentBodyMaxLength+1)}, ErrCommentBodyTooLong},
		{"bad drawing", CommentEdit{Body: "x", Drawing: []Stroke{{Tool: DrawingToolRect}}}, ErrDrawingPoints},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := c.edit.Normalize()
			if !errors.Is(err, c.want) || (err == nil && got.Body != cleanText(c.edit.Body)) {
				t.Fatalf("got %+v %v", got, err)
			}
		})
	}
}

func TestCommentTimeAndOwnership(t *testing.T) {
	comment := Comment{VersionID: 4, Frame: 45}
	if comment.AtMs(thirtyFps) != 1500 {
		t.Fatal("frame 45 at 30 fps is 1.5 s")
	}
	if !comment.BelongsTo(Version{ID: 4}) || comment.BelongsTo(Version{ID: 5}) {
		t.Fatal("ownership")
	}
	if !DrawingToolArrow.Valid() || DrawingTool("").Valid() {
		t.Fatal("tools")
	}
}
