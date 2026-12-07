package domain

const TranscriptWindowMs int64 = 5000

type TranscriptSegment struct {
	StartMs int64
	EndMs   int64
	Text    string
}

func CleanSegments(segments []TranscriptSegment, durationMs int64) []TranscriptSegment {
	cleaned := make([]TranscriptSegment, 0, len(segments))
	for _, segment := range segments {
		text := cleanText(segment.Text)
		start, end := max(segment.StartMs, 0), min(segment.EndMs, durationMs)
		if text == "" || start >= durationMs || end <= start {
			continue
		}
		cleaned = append(cleaned, TranscriptSegment{StartMs: start, EndMs: end, Text: text})
	}
	return cleaned
}

func SegmentsAround(segments []TranscriptSegment, atMs int64) []TranscriptSegment {
	from, to := atMs-TranscriptWindowMs, atMs+TranscriptWindowMs
	var near []TranscriptSegment
	for _, segment := range segments {
		if segment.EndMs > from && segment.StartMs < to {
			near = append(near, segment)
		}
	}
	return near
}
