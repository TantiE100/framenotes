package domain

import (
	"math"
	"testing"
)

func video(container string, durationMs int64) MediaInfo {
	return MediaInfo{Container: container, DurationMs: durationMs, HasVideo: true, HasAudio: true, Width: 1920, Height: 1080, FrameRate: FrameRate{Num: 30, Den: 1}}
}

func TestMediaValidate(t *testing.T) {
	cases := []struct {
		name      string
		extension string
		info      MediaInfo
		want      error
	}{
		{"mp4", "mp4", video("mov,mp4,m4a,3gp,3g2,mj2", 1000), nil},
		{"mov", "mov", video("mov,mp4,m4a,3gp,3g2,mj2", 1000), nil},
		{"webm", "webm", video("matroska,webm", 1000), nil},
		{"mp3", "mp3", MediaInfo{Container: "mp3", DurationMs: 1000, HasAudio: true}, nil},
		{"wav", "wav", MediaInfo{Container: "wav", DurationMs: 1000, HasAudio: true}, nil},
		{"m4a", "m4a", MediaInfo{Container: "mov,mp4,m4a,3gp,3g2,mj2", DurationMs: 1000, HasAudio: true}, nil},
		{"exactly sixty minutes", "mp4", video("mp4", RecordingMaxDurationMs), nil},
		{"one millisecond over", "mp4", video("mp4", RecordingMaxDurationMs+1), ErrMediaTooLong},
		{"extension not allowed", "avi", video("avi", 1000), ErrMediaFormat},
		{"container of another family", "mp4", video("matroska,webm", 1000), ErrMediaFormat},
		{"no audio and no video", "mp4", MediaInfo{Container: "mp4", DurationMs: 1000}, ErrMediaEmpty},
		{"zero duration", "wav", MediaInfo{Container: "wav", HasAudio: true}, ErrMediaUnreadable},
		{"video without size", "mp4", MediaInfo{Container: "mp4", DurationMs: 1000, HasVideo: true}, ErrMediaUnreadable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.info.Validate(c.extension); got != c.want {
				t.Fatalf("expected %v, got %v", c.want, got)
			}
		})
	}
}

func TestExtension(t *testing.T) {
	if Extension("Reunión.MP4") != "mp4" || Extension("sin-extension") != "" || !AllowedExtension("webm") || AllowedExtension("exe") {
		t.Fatal("extension helpers")
	}
	if RecordingMaxBytes != 2147483648 || RecordingMaxDurationMs != 3600000 {
		t.Fatal("recording limits")
	}
}

func TestFrameRate(t *testing.T) {
	if (FrameRate{}).Valid() || (FrameRate{Num: 30, Den: 0}).Valid() || !(FrameRate{Num: 30000, Den: 1001}).Valid() {
		t.Fatal("validity")
	}
	if (FrameRate{}).Float() != 0 || math.Abs((FrameRate{Num: 30000, Den: 1001}).Float()-29.97) > 0.01 {
		t.Fatal("float")
	}
}

func TestWaveform(t *testing.T) {
	if len(FlatWaveform()) != WaveformPeaks {
		t.Fatal("flat waveform length")
	}
	peaks := make([]float64, WaveformPeaks)
	peaks[0], peaks[1], peaks[2], peaks[3] = -1, 2, math.NaN(), 0.5
	normalized, err := NormalizeWaveform(peaks)
	if err != nil || normalized[0] != 0 || normalized[1] != 1 || normalized[2] != 0 || normalized[3] != 0.5 {
		t.Fatalf("normalized %v %v", normalized[:4], err)
	}
	if _, err := NormalizeWaveform(peaks[:10]); err == nil {
		t.Fatal("a waveform of another length is rejected")
	}
}

func TestPreparedMediaValidate(t *testing.T) {
	cases := []struct {
		media    PreparedMedia
		hasVideo bool
		ok       bool
	}{
		{PreparedMedia{DurationMs: 1000, Width: 10, Height: 10}, true, true},
		{PreparedMedia{DurationMs: 1000}, false, true},
		{PreparedMedia{DurationMs: 0, Width: 10, Height: 10}, true, false},
		{PreparedMedia{DurationMs: 1000, Width: 0, Height: 10}, true, false},
		{PreparedMedia{DurationMs: 1000, Width: 10, Height: 0}, true, false},
	}
	for index, c := range cases {
		if (c.media.Validate(c.hasVideo) == nil) != c.ok {
			t.Errorf("case %d", index)
		}
	}
}
