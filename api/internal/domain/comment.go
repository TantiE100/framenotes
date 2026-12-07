package domain

import (
	"math"
	"time"
)

const (
	CommentBodyMaxLength = 2000
	DrawingMaxStrokes    = 50
	DrawingMaxPoints     = 500
	shapePoints          = 2
)

var (
	ErrCommentNotFound       = notFound("El comentario no existe.").WithCode("comment_not_found")
	ErrCommentBodyRequired   = invalid("Escribe el comentario.").WithField("body")
	ErrCommentBodyTooLong    = invalid("El comentario puede tener hasta 2000 caracteres.").WithField("body")
	ErrDrawingTool           = invalid("El dibujo usa una herramienta que no existe.").WithField("drawing")
	ErrDrawingTooManyStrokes = invalid("El dibujo tiene demasiados trazos.").WithField("drawing")
	ErrDrawingTooManyPoints  = invalid("Un trazo del dibujo tiene demasiados puntos.").WithField("drawing")
	ErrDrawingPoints         = invalid("Un trazo del dibujo no tiene los puntos que necesita.").WithField("drawing")
	ErrDrawingOutOfFrame     = invalid("El dibujo se sale del cuadro.").WithField("drawing")
)

type DrawingTool string

const (
	DrawingToolPen   DrawingTool = "pen"
	DrawingToolRect  DrawingTool = "rect"
	DrawingToolArrow DrawingTool = "arrow"
)

type Point struct {
	X float64
	Y float64
}

type Stroke struct {
	Tool   DrawingTool
	Points []Point
}

type Comment struct {
	ID        int64
	VersionID int64
	Frame     int
	Author    string
	Body      string
	Drawing   []Stroke
	NoChange  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CommentDraft struct {
	Frame   int
	Author  string
	Body    string
	Drawing []Stroke
}

type CommentEdit struct {
	Body    string
	Drawing []Stroke
}

func (t DrawingTool) Valid() bool {
	return t == DrawingToolPen || t == DrawingToolRect || t == DrawingToolArrow
}

func (p Point) inFrame() bool {
	return !math.IsNaN(p.X) && !math.IsNaN(p.Y) && p.X >= 0 && p.X <= 1 && p.Y >= 0 && p.Y <= 1
}

func ValidateDrawing(drawing []Stroke) error {
	if len(drawing) > DrawingMaxStrokes {
		return ErrDrawingTooManyStrokes
	}
	for _, stroke := range drawing {
		if err := validateStroke(stroke); err != nil {
			return err
		}
	}
	return nil
}

func validateStroke(stroke Stroke) error {
	if !stroke.Tool.Valid() {
		return ErrDrawingTool
	}
	if len(stroke.Points) > DrawingMaxPoints {
		return ErrDrawingTooManyPoints
	}
	if stroke.Tool == DrawingToolPen && len(stroke.Points) == 0 {
		return ErrDrawingPoints
	}
	if stroke.Tool != DrawingToolPen && len(stroke.Points) != shapePoints {
		return ErrDrawingPoints
	}
	for _, point := range stroke.Points {
		if !point.inFrame() {
			return ErrDrawingOutOfFrame
		}
	}
	return nil
}

func normalizeBody(body string) (string, error) {
	cleaned := cleanText(body)
	switch {
	case cleaned == "":
		return "", ErrCommentBodyRequired
	case textLength(cleaned) > CommentBodyMaxLength:
		return "", ErrCommentBodyTooLong
	}
	return cleaned, nil
}

func (d CommentDraft) Normalize(version Version) (CommentDraft, error) {
	author, err := NormalizeReviewerName(d.Author)
	if err != nil {
		return CommentDraft{}, err
	}
	body, err := normalizeBody(d.Body)
	if err != nil {
		return CommentDraft{}, err
	}
	if !version.ContainsFrame(d.Frame) {
		return CommentDraft{}, ErrFrameOutOfRange
	}
	if err := ValidateDrawing(d.Drawing); err != nil {
		return CommentDraft{}, err
	}
	return CommentDraft{Frame: d.Frame, Author: author, Body: body, Drawing: d.Drawing}, nil
}

func (e CommentEdit) Normalize() (CommentEdit, error) {
	body, err := normalizeBody(e.Body)
	if err != nil {
		return CommentEdit{}, err
	}
	if err := ValidateDrawing(e.Drawing); err != nil {
		return CommentEdit{}, err
	}
	return CommentEdit{Body: body, Drawing: e.Drawing}, nil
}

func (c Comment) AtMs(rate FrameRate) int64 {
	return rate.FrameToMs(c.Frame)
}

func (c Comment) BelongsTo(version Version) bool {
	return c.VersionID == version.ID
}
