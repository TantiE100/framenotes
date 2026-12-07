package domain

import "strings"

const (
	UploadMaxBytes      int64 = 1 << 30
	UploadMaxDurationMs int64 = 10 * 60 * 1000
	containerMP4              = "mp4"
	containerMOV              = "mov"
)

var (
	ErrMediaFormat     = invalid("El archivo no es un MP4 ni un MOV.").WithField("file")
	ErrMediaNoVideo    = invalid("El archivo no tiene video.").WithField("file")
	ErrMediaUnreadable = invalid("No se pudo leer la duración ni los cuadros por segundo del video.").WithField("file")
	ErrMediaTooLong    = invalid("El video dura más de 10 minutos.").WithField("file")
)

type MediaInfo struct {
	Container   string
	VideoCodec  string
	PixelFormat string
	DurationMs  int64
	FrameRate   FrameRate
	Width       int
	Height      int
	HasVideo    bool
	HasAudio    bool
}

type FrameSide string

const (
	FrameSideBefore FrameSide = "before"
	FrameSideAfter  FrameSide = "after"
)

func (s FrameSide) Valid() bool {
	return s == FrameSideBefore || s == FrameSideAfter
}

func (m MediaInfo) AllowedContainer() bool {
	for _, name := range strings.Split(strings.ToLower(m.Container), ",") {
		if name == containerMP4 || name == containerMOV {
			return true
		}
	}
	return false
}

func (m MediaInfo) Validate() error {
	switch {
	case !m.AllowedContainer():
		return ErrMediaFormat
	case !m.HasVideo:
		return ErrMediaNoVideo
	case m.DurationMs <= 0 || !m.FrameRate.Valid() || m.Width <= 0 || m.Height <= 0:
		return ErrMediaUnreadable
	case m.DurationMs > UploadMaxDurationMs:
		return ErrMediaTooLong
	}
	return nil
}
