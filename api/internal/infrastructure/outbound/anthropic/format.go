package anthropic

import (
	"encoding/base64"
	"fmt"
	"math"
	"strings"

	"framenotes/api/internal/domain"
)

const (
	millisPerSecond = 1000
	secondsPerMin   = 60
)

func encodeBase64(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

func clock(ms int64) string {
	totalSeconds := max(ms, 0) / millisPerSecond
	return fmt.Sprintf("%02d:%02d", totalSeconds/secondsPerMin, totalSeconds%secondsPerMin)
}

func citation(versionNumber int, ms int64) string {
	return fmt.Sprintf("[v%d · %s]", versionNumber, clock(ms))
}

func frameMs(frame int, rate domain.FrameRate) int64 {
	if rate.Num <= 0 || rate.Den <= 0 {
		return 0
	}
	return int64(math.Round(float64(frame) * millisPerSecond * float64(rate.Den) / float64(rate.Num)))
}

func point(p domain.Point) string {
	return fmt.Sprintf("(%.2f, %.2f)", p.X, p.Y)
}

func describeStroke(stroke domain.Stroke) string {
	if len(stroke.Points) == 0 {
		return ""
	}
	first, last := stroke.Points[0], stroke.Points[len(stroke.Points)-1]
	switch stroke.Tool {
	case domain.DrawingToolRect:
		minX, minY, maxX, maxY := bounds(stroke.Points)
		return fmt.Sprintf("rectángulo con esquinas %s y %s", point(domain.Point{X: minX, Y: minY}), point(domain.Point{X: maxX, Y: maxY}))
	case domain.DrawingToolArrow:
		return fmt.Sprintf("flecha desde %s hasta %s", point(first), point(last))
	default:
		minX, minY, maxX, maxY := bounds(stroke.Points)
		return fmt.Sprintf("trazo libre de %d puntos desde %s hasta %s, dentro de la zona %s a %s",
			len(stroke.Points), point(first), point(last),
			point(domain.Point{X: minX, Y: minY}), point(domain.Point{X: maxX, Y: maxY}))
	}
}

func bounds(points []domain.Point) (minX, minY, maxX, maxY float64) {
	minX, minY = points[0].X, points[0].Y
	maxX, maxY = minX, minY
	for _, p := range points[1:] {
		minX, minY = math.Min(minX, p.X), math.Min(minY, p.Y)
		maxX, maxY = math.Max(maxX, p.X), math.Max(maxY, p.Y)
	}
	return minX, minY, maxX, maxY
}

func describeDrawing(drawing []domain.Stroke) string {
	var parts []string
	for _, stroke := range drawing {
		if description := describeStroke(stroke); description != "" {
			parts = append(parts, description)
		}
	}
	if len(parts) == 0 {
		return "ninguno"
	}
	return strings.Join(parts, "; ")
}

func describeSpeech(segments []domain.TranscriptSegment) string {
	if len(segments) == 0 {
		return "(sin voz en este tramo)"
	}
	var lines []string
	for _, segment := range segments {
		lines = append(lines, fmt.Sprintf("[%s–%s] %s", clock(segment.StartMs), clock(segment.EndMs), segment.Text))
	}
	return strings.Join(lines, "\n")
}
