package testsupport

import (
	"context"
	"slices"
	"sync"

	"framenotes/api/internal/domain"
)

type Transcripts struct {
	Failures
	mu     sync.Mutex
	byItem map[int64][]domain.TranscriptSegment
}

func NewTranscripts() *Transcripts {
	return &Transcripts{byItem: map[int64][]domain.TranscriptSegment{}}
}

func (t *Transcripts) ListByVersion(_ context.Context, versionID int64) ([]domain.TranscriptSegment, error) {
	if err := t.check("ListByVersion"); err != nil {
		return nil, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	listed := slices.Clone(t.byItem[versionID])
	slices.SortStableFunc(listed, func(a, b domain.TranscriptSegment) int { return int(a.StartMs - b.StartMs) })
	return listed, nil
}

func (t *Transcripts) Replace(_ context.Context, versionID int64, segments []domain.TranscriptSegment) error {
	if err := t.check("Replace"); err != nil {
		return err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.byItem[versionID] = slices.Clone(segments)
	return nil
}
