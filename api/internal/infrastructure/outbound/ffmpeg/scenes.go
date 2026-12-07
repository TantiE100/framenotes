package ffmpeg

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"framenotes/api/internal/domain"
)

const (
	sceneSampleRate  = 2
	sceneSampleWidth = 480
)

func (p *Processor) SceneScores(ctx context.Context, media string) ([]domain.SceneScore, error) {
	output, err := execute(ctx, ffmpegBinary, []string{"-nostdin", "-hide_banner", "-loglevel", "error"},
		"-i", media,
		"-an",
		"-vf", fmt.Sprintf("fps=%d,scale=%d:-2,select='gte(scene,0)',metadata=print:file=-", sceneSampleRate, sceneSampleWidth),
		"-f", "null", "-",
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ffmpegBinary, err)
	}
	return parseScores(string(output))
}

func parseScores(output string) ([]domain.SceneScore, error) {
	var scores []domain.SceneScore
	var at int64
	var haveTime bool
	for _, line := range strings.Split(output, "\n") {
		if _, after, found := strings.Cut(line, "pts_time:"); found {
			seconds, err := strconv.ParseFloat(strings.TrimSpace(after), 64)
			if err != nil {
				return nil, fmt.Errorf("parse scene time %q: %w", line, err)
			}
			at, haveTime = int64(seconds*millisPerSecond+0.5), true
			continue
		}
		if _, after, found := strings.Cut(line, "lavfi.scene_score="); found {
			score, err := strconv.ParseFloat(strings.TrimSpace(after), 64)
			if err != nil || !haveTime {
				return nil, fmt.Errorf("parse scene score %q", line)
			}
			scores = append(scores, domain.SceneScore{AtMs: at, Score: score})
			haveTime = false
		}
	}
	return scores, nil
}
