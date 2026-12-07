package domain

import (
	"path"
	"strings"
)

const (
	RecordingMaxBytes      int64 = 2 << 30
	RecordingMaxDurationMs int64 = 60 * 60 * 1000
	WaveformPeaks                = 1000
)

var (
	ErrMediaFormat     = invalid("El formato del archivo no está permitido. Usa MP4, MOV, WebM, MP3, M4A o WAV.").WithField("file")
	ErrMediaEmpty      = invalid("El archivo no tiene audio ni video.").WithField("file")
	ErrMediaUnreadable = invalid("No se pudo leer la grabación.").WithField("file")
	ErrMediaTooLong    = invalid("La grabación dura más de 60 minutos.").WithField("file")
	ErrMediaTooLarge   = invalid("La grabación pesa más de 2 GB.").WithField("file")
	ErrMediaMissing    = notFound("El archivo no está disponible.").WithCode("media_missing")
	ErrUploadMissing   = invalid("Falta el archivo de la grabación.").WithField("file")
)

var (
	RecordingExtensions = []string{"mp4", "mov", "webm", "mp3", "m4a", "wav"}
	RecordingMediaTypes = []string{
		"video/mp4", "video/quicktime", "video/webm", "audio/webm", "audio/mpeg",
		"audio/mp4", "audio/x-m4a", "audio/wav", "audio/x-wav",
	}
)

var containerFamilies = map[string][]string{
	"mp4":  {"mov", "mp4", "m4a"},
	"mov":  {"mov", "mp4", "m4a"},
	"m4a":  {"mov", "mp4", "m4a"},
	"webm": {"matroska", "webm"},
	"mp3":  {"mp3"},
	"wav":  {"wav"},
}

type FrameRate struct {
	Num int
	Den int
}

func (r FrameRate) Valid() bool {
	return r.Num > 0 && r.Den > 0
}

func (r FrameRate) Float() float64 {
	if !r.Valid() {
		return 0
	}
	return float64(r.Num) / float64(r.Den)
}

type MediaInfo struct {
	Container    string
	CreationTime string
	VideoCodec   string
	PixelFormat  string
	DurationMs   int64
	FrameRate    FrameRate
	Width        int
	Height       int
	HasVideo     bool
	HasAudio     bool
}

func Extension(filename string) string {
	return strings.TrimPrefix(strings.ToLower(path.Ext(filename)), ".")
}

func AllowedExtension(extension string) bool {
	_, allowed := containerFamilies[extension]
	return allowed
}

func (m MediaInfo) InFamily(extension string) bool {
	for _, name := range strings.Split(strings.ToLower(m.Container), ",") {
		for _, member := range containerFamilies[extension] {
			if name == member {
				return true
			}
		}
	}
	return false
}

func (m MediaInfo) Validate(extension string) error {
	switch {
	case !AllowedExtension(extension) || !m.InFamily(extension):
		return ErrMediaFormat
	case !m.HasVideo && !m.HasAudio:
		return ErrMediaEmpty
	case m.DurationMs <= 0:
		return ErrMediaUnreadable
	case m.HasVideo && (m.Width <= 0 || m.Height <= 0):
		return ErrMediaUnreadable
	case m.DurationMs > RecordingMaxDurationMs:
		return ErrMediaTooLong
	}
	return nil
}

func FlatWaveform() []float64 {
	return make([]float64, WaveformPeaks)
}

func NormalizeWaveform(peaks []float64) ([]float64, error) {
	if len(peaks) != WaveformPeaks {
		return nil, ErrProcessingNormalize
	}
	normalized := make([]float64, len(peaks))
	for index, peak := range peaks {
		switch {
		case peak < 0 || peak != peak:
			normalized[index] = 0
		case peak > 1:
			normalized[index] = 1
		default:
			normalized[index] = peak
		}
	}
	return normalized, nil
}

type PreparedMedia struct {
	DurationMs int64
	Width      int
	Height     int
	Waveform   []float64
}

func (p PreparedMedia) Validate(hasVideo bool) error {
	if p.DurationMs <= 0 || (hasVideo && (p.Width <= 0 || p.Height <= 0)) {
		return ErrProcessingUnreadable
	}
	return nil
}
