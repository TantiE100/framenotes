package sherpa

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"

	"framenotes/api/internal/domain"

	sherpa "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"
)

const (
	clusteringThreshold = 0.7
	minDurationOn       = 0.3
	minDurationOff      = 0.5
	autoSpeakerCount    = -1
	millisPerSecond     = 1000
)

var (
	ErrInvalidModels = errors.New("diarization models could not be loaded")
	ErrUnreadable    = errors.New("audio could not be read")
	ErrSampleRate    = errors.New("audio sample rate does not match the model")
)

type Diarizer struct {
	segmentationModel string
	embeddingModel    string
	threads           int
}

func NewDiarizer(segmentationModel, embeddingModel string) *Diarizer {
	return &Diarizer{segmentationModel: segmentationModel, embeddingModel: embeddingModel, threads: runtime.NumCPU()}
}

func (d *Diarizer) Diarize(ctx context.Context, audioPath string) ([]domain.SpeechTurn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if _, err := os.Stat(audioPath); err != nil {
		return nil, fmt.Errorf("diarize input: %w", err)
	}
	config := sherpa.OfflineSpeakerDiarizationConfig{}
	config.Segmentation.Pyannote.Model = d.segmentationModel
	config.Segmentation.NumThreads = d.threads
	config.Embedding.Model = d.embeddingModel
	config.Embedding.NumThreads = d.threads
	config.Clustering.NumClusters = autoSpeakerCount
	config.Clustering.Threshold = clusteringThreshold
	config.MinDurationOn = minDurationOn
	config.MinDurationOff = minDurationOff

	diarizer := sherpa.NewOfflineSpeakerDiarization(&config)
	if diarizer == nil {
		return nil, ErrInvalidModels
	}
	defer sherpa.DeleteOfflineSpeakerDiarization(diarizer)

	wave := sherpa.ReadWave(audioPath)
	if wave == nil {
		return nil, ErrUnreadable
	}
	if wave.SampleRate != diarizer.SampleRate() {
		return nil, ErrSampleRate
	}
	segments := diarizer.Process(wave.Samples)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	turns := make([]domain.SpeechTurn, 0, len(segments))
	for _, segment := range segments {
		turns = append(turns, domain.SpeechTurn{
			StartMs: int64(float64(segment.Start)*millisPerSecond + 0.5),
			EndMs:   int64(float64(segment.End)*millisPerSecond + 0.5),
			Group:   segment.Speaker,
		})
	}
	return turns, nil
}
