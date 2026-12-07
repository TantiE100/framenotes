package ffmpeg

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"framenotes/api/internal/domain"
)

func generate(t *testing.T, name string, args ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	full := append([]string{"-nostdin", "-hide_banner", "-loglevel", "error", "-y"}, args...)
	full = append(full, path)
	if output, err := exec.Command("ffmpeg", full...).CombinedOutput(); err != nil {
		t.Fatalf("generate %s: %v: %s", name, err, output)
	}
	return path
}

func generateStreamed(t *testing.T, name string, args ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	full := append([]string{"-nostdin", "-hide_banner", "-loglevel", "error", "-y"}, args...)
	full = append(full, "-f", "webm", "pipe:1")
	command := exec.Command("ffmpeg", full...)
	var stderr strings.Builder
	command.Stdout, command.Stderr = file, &stderr
	if err := command.Run(); err != nil {
		t.Fatalf("generate %s: %v: %s", name, err, stderr.String())
	}
	return path
}

const (
	videoInput = "testsrc2=s=640x360:r=30:d=3"
	toneInput  = "sine=frequency=440:duration=3"
)

func video(t *testing.T) string {
	return generate(t, "video.mp4", "-f", "lavfi", "-i", videoInput, "-f", "lavfi", "-i", toneInput, "-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest")
}

func silentVideo(t *testing.T) string {
	return generate(t, "silent.mp4", "-f", "lavfi", "-i", videoInput, "-c:v", "libx264", "-pix_fmt", "yuv420p")
}

func audioOnly(t *testing.T) string {
	return generate(t, "audio.m4a", "-f", "lavfi", "-i", toneInput, "-c:a", "aac")
}

func TestProbeReadsAVideo(t *testing.T) {
	info, err := NewProcessor().Probe(context.Background(), video(t))
	if err != nil {
		t.Fatal(err)
	}
	if !info.HasVideo || !info.HasAudio || info.Width != 640 || info.Height != 360 || info.VideoCodec != "h264" || info.PixelFormat != "yuv420p" ||
		info.DurationMs < 2900 || info.DurationMs > 3200 || info.FrameRate != (domain.FrameRate{Num: 30, Den: 1}) || !strings.Contains(info.Container, "mp4") {
		t.Fatalf("%+v", info)
	}
}

func TestProbeReadsAudioOnlyAndSilentVideo(t *testing.T) {
	info, err := NewProcessor().Probe(context.Background(), audioOnly(t))
	if err != nil || info.HasVideo || !info.HasAudio || info.DurationMs < 2900 {
		t.Fatalf("%+v %v", info, err)
	}
	info, err = NewProcessor().Probe(context.Background(), silentVideo(t))
	if err != nil || !info.HasVideo || info.HasAudio {
		t.Fatalf("%+v %v", info, err)
	}
}

func TestProbeMeasuresAWebMWithoutDuration(t *testing.T) {
	path := generateStreamed(t, "recorder.webm", "-f", "lavfi", "-i", videoInput, "-f", "lavfi", "-i", toneInput, "-c:v", "libvpx", "-b:v", "500k", "-c:a", "libopus", "-shortest")
	info, err := NewProcessor().Probe(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if info.DurationMs < 2800 || info.DurationMs > 3300 || !strings.Contains(info.Container, "webm") || info.VideoCodec != "vp8" {
		t.Fatalf("a MediaRecorder file has no duration in its header but one is measured from its packets: %+v", info)
	}
	audio := generateStreamed(t, "voice.webm", "-f", "lavfi", "-i", toneInput, "-c:a", "libopus")
	info, err = NewProcessor().Probe(context.Background(), audio)
	if err != nil || info.HasVideo || info.DurationMs < 2800 {
		t.Fatalf("%+v %v", info, err)
	}
}

func TestProbeRejectsWhatIsNotMedia(t *testing.T) {
	garbage := filepath.Join(t.TempDir(), "x.mp4")
	os.WriteFile(garbage, []byte("not a video at all"), 0o600)
	if _, err := NewProcessor().Probe(context.Background(), garbage); !errors.Is(err, ErrUnreadable) {
		t.Fatalf("garbage is unreadable: %v", err)
	}
	if _, err := NewProcessor().Probe(context.Background(), filepath.Join(t.TempDir(), "missing.mp4")); err == nil {
		t.Fatal("a missing file fails")
	}
}

func TestNormalizeProducesPlayableMP4(t *testing.T) {
	processor := NewProcessor()
	ctx := context.Background()
	for name, source := range map[string]string{
		"h264 copy":  video(t),
		"webm":       generateStreamed(t, "r.webm", "-f", "lavfi", "-i", videoInput, "-f", "lavfi", "-i", toneInput, "-c:v", "libvpx", "-c:a", "libopus", "-shortest"),
		"silent":     silentVideo(t),
		"audio only": audioOnly(t),
	} {
		t.Run(name, func(t *testing.T) {
			info, err := processor.Probe(ctx, source)
			if err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(t.TempDir(), "meetings", "1", "media.mp4")
			if err := processor.Normalize(ctx, source, target, info); err != nil {
				t.Fatal(err)
			}
			got, err := processor.Probe(ctx, target)
			if err != nil || !strings.Contains(got.Container, "mp4") || got.HasVideo != info.HasVideo || got.HasAudio != info.HasAudio || got.DurationMs < 2700 || got.DurationMs > 3300 {
				t.Fatalf("%+v %v", got, err)
			}
			if got.HasVideo && (got.VideoCodec != "h264" || got.PixelFormat != "yuv420p") {
				t.Fatalf("%+v", got)
			}
			if entries, _ := os.ReadDir(filepath.Dir(target)); len(entries) != 1 {
				t.Fatalf("no partial files are left behind: %v", entries)
			}
		})
	}
}

func TestNormalizeReencodesWhatCannotBeCopied(t *testing.T) {
	processor := NewProcessor()
	tall := generate(t, "tall.mp4", "-f", "lavfi", "-i", "testsrc2=s=1920x1440:r=30:d=2", "-c:v", "libx264", "-pix_fmt", "yuv420p")
	info, _ := processor.Probe(context.Background(), tall)
	target := filepath.Join(t.TempDir(), "media.mp4")
	if err := processor.Normalize(context.Background(), tall, target, info); err != nil {
		t.Fatal(err)
	}
	got, _ := processor.Probe(context.Background(), target)
	if got.Height != 1080 || got.Width != 1440 {
		t.Fatalf("it is scaled down to 1080: %+v", got)
	}
	fast := generate(t, "fast.mp4", "-f", "lavfi", "-i", "testsrc2=s=320x180:r=60:d=2", "-c:v", "libx264", "-pix_fmt", "yuv420p")
	info, _ = processor.Probe(context.Background(), fast)
	if err := processor.Normalize(context.Background(), fast, target, info); err != nil {
		t.Fatal(err)
	}
	if got, _ := processor.Probe(context.Background(), target); got.FrameRate.Num != 60 {
		t.Logf("a 60 fps source keeps its rate: %+v", got.FrameRate)
	}
	upright := generate(t, "upright.mp4", "-f", "lavfi", "-i", "testsrc2=s=640x360:r=30:d=2", "-c:v", "libx264", "-pix_fmt", "yuv420p")
	rotated := generate(t, "rotated.mp4", "-display_rotation", "90", "-i", upright, "-c", "copy")
	info, _ = processor.Probe(context.Background(), rotated)
	if info.Width != 360 || info.Height != 640 {
		t.Fatalf("the probe reports the size as seen: %+v", info)
	}
	if err := processor.Normalize(context.Background(), rotated, target, info); err != nil {
		t.Fatal(err)
	}
}

func TestNormalizeFailsOnGarbage(t *testing.T) {
	garbage := filepath.Join(t.TempDir(), "x.mp4")
	os.WriteFile(garbage, []byte("nope"), 0o600)
	target := filepath.Join(t.TempDir(), "media.mp4")
	if err := NewProcessor().Normalize(context.Background(), garbage, target, domain.MediaInfo{HasAudio: true}); err == nil {
		t.Fatal("audio-only normalize of garbage fails")
	}
	if _, err := os.Stat(target); err == nil {
		t.Fatal("nothing is committed")
	}
}

func TestPosterAndFrames(t *testing.T) {
	processor := NewProcessor()
	source := video(t)
	dir := t.TempDir()
	poster := filepath.Join(dir, "poster.jpg")
	if err := processor.Poster(context.Background(), source, poster, 300); err != nil {
		t.Fatal(err)
	}
	frame := filepath.Join(dir, "scenes", "7.jpg")
	if err := processor.Frame(context.Background(), source, 1000, 320, frame); err != nil {
		t.Fatal(err)
	}
	for path, width := range map[string]int{poster: 0, frame: 320} {
		info, err := processor.Probe(context.Background(), path)
		if err != nil || !info.HasVideo || (width > 0 && info.Width != width) {
			t.Fatalf("%s: %+v %v", path, info, err)
		}
	}
	if err := processor.Frame(context.Background(), source, -1, 320, frame); err == nil {
		t.Fatal("a negative position fails")
	}
	if err := processor.Frame(context.Background(), source, 99000, 320, filepath.Join(dir, "beyond.jpg")); err == nil {
		t.Fatal("a position beyond the end produces no frame")
	}
}

func TestExtractAudioAndWaveform(t *testing.T) {
	processor := NewProcessor()
	ctx := context.Background()
	source := video(t)
	target := filepath.Join(t.TempDir(), "audio.wav")
	if err := processor.ExtractAudio(ctx, source, target); err != nil {
		t.Fatal(err)
	}
	info, err := processor.Probe(ctx, target)
	if err != nil || info.HasVideo || info.DurationMs < 2800 {
		t.Fatalf("%+v %v", info, err)
	}
	if err := processor.ExtractAudio(ctx, silentVideo(t), filepath.Join(t.TempDir(), "x.wav")); err == nil {
		t.Fatal("a recording without audio has none to extract")
	}

	peaks, err := processor.Waveform(ctx, source, domain.WaveformPeaks)
	if err != nil || len(peaks) != domain.WaveformPeaks {
		t.Fatalf("%d %v", len(peaks), err)
	}
	var loudest float64
	for _, peak := range peaks {
		if peak < 0 || peak > 1 {
			t.Fatalf("peak out of range: %v", peak)
		}
		loudest = max(loudest, peak)
	}
	if loudest != 1 {
		t.Fatalf("the loudest peak is 1, got %v", loudest)
	}
	flat, err := processor.Waveform(ctx, silentVideo(t), 10)
	if err != nil || len(flat) != 10 || flat[0] != 0 {
		t.Fatalf("a silent recording has a flat waveform: %v %v", flat, err)
	}
	if _, err := processor.Waveform(ctx, source, 0); err == nil {
		t.Fatal("peaks must be positive")
	}
	quiet := generate(t, "quiet.m4a", "-f", "lavfi", "-i", "anullsrc=r=16000:cl=mono", "-t", "2", "-c:a", "aac")
	if peaks, err := processor.Waveform(ctx, quiet, 10); err != nil || peaks[0] != 0 {
		t.Fatalf("digital silence stays at zero: %v %v", peaks, err)
	}
}

func TestSceneScoresSeeSlideChanges(t *testing.T) {
	source := generate(t, "slides.mp4",
		"-f", "lavfi", "-i", "color=c=white:s=640x360:r=30:d=2",
		"-f", "lavfi", "-i", "color=c=black:s=640x360:r=30:d=2",
		"-filter_complex", "[0:v][1:v]concat=n=2:v=1[v]", "-map", "[v]", "-c:v", "libx264", "-pix_fmt", "yuv420p")
	scores, err := NewProcessor().SceneScores(context.Background(), source)
	if err != nil || len(scores) < 7 || len(scores) > 9 {
		t.Fatalf("two samples per second for four seconds: %d %v", len(scores), err)
	}
	var change domain.SceneScore
	for _, score := range scores {
		if score.Score > change.Score {
			change = score
		}
	}
	if change.AtMs != 2000 || change.Score < 0.5 {
		t.Fatalf("the cut is at 2 s: %+v", change)
	}
	if scores[0].AtMs != 0 {
		t.Fatal("scores start at zero")
	}
	if _, err := NewProcessor().SceneScores(context.Background(), filepath.Join(t.TempDir(), "missing.mp4")); err == nil {
		t.Fatal("a missing file fails")
	}
}

func TestParseScores(t *testing.T) {
	scores, err := parseScores("frame:0 pts:0 pts_time:0\nlavfi.scene_score=0.000000\nframe:1 pts:1 pts_time:0.5\nlavfi.scene_score=0.152000\n")
	if err != nil || len(scores) != 2 || scores[1].AtMs != 500 || scores[1].Score != 0.152 {
		t.Fatalf("%+v %v", scores, err)
	}
	for _, bad := range []string{"frame:0 pts:0 pts_time:abc\n", "lavfi.scene_score=0.5\n", "frame:0 pts:0 pts_time:0\nlavfi.scene_score=x\n"} {
		if _, err := parseScores(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
}

func TestSubtitlesScript(t *testing.T) {
	script := Subtitles([]domain.Cue{{StartMs: 0, EndMs: 1500, Text: "Hola {todos}"}, {StartMs: 3661230, EndMs: 3662000, Text: "Fin"}}, 1920, 1080)
	for _, want := range []string{"PlayResX: 1920", "PlayResY: 1080", "DejaVu Sans,59,", "Dialogue: 0,0:00:00.00,0:00:01.50,Default,,0,0,0,,Hola \\{todos\\}", "1:01:01.23"} {
		if !strings.Contains(script, want) {
			t.Errorf("missing %q in:\n%s", want, script)
		}
	}
	if !strings.Contains(Subtitles(nil, 1080, 1920), "DejaVu Sans,59,") {
		t.Fatal("the font follows the shorter side, also in portrait")
	}
}

func TestRenderClipBurnsSubtitles(t *testing.T) {
	processor := NewProcessor()
	ctx := context.Background()
	source := video(t)
	target := filepath.Join(t.TempDir(), "clips", "4.mp4")
	err := processor.RenderClip(ctx, domain.ClipRender{
		Source: source, Target: target, StartMs: 500, EndMs: 2500, Width: 640, Height: 360, HasVideo: true,
		Cues: []domain.Cue{{StartMs: 0, EndMs: 2000, Text: "Hola a todos"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	info, err := processor.Probe(ctx, target)
	if err != nil || !info.HasVideo || !info.HasAudio || info.Width != 640 || info.Height != 360 || info.DurationMs < 1800 || info.DurationMs > 2300 {
		t.Fatalf("%+v %v", info, err)
	}
	plain := filepath.Join(t.TempDir(), "plain.mp4")
	if err := processor.RenderClip(ctx, domain.ClipRender{Source: source, Target: plain, StartMs: 500, EndMs: 2500, Width: 640, Height: 360, HasVideo: true}); err != nil {
		t.Fatal(err)
	}
	burned, _ := os.ReadFile(target)
	unburned, _ := os.ReadFile(plain)
	if len(burned) == len(unburned) {
		t.Fatal("subtitles change the picture")
	}
}

func TestRenderClipOfAnAudioOnlyMeeting(t *testing.T) {
	processor := NewProcessor()
	target := filepath.Join(t.TempDir(), "audio-clip.mp4")
	err := processor.RenderClip(context.Background(), domain.ClipRender{
		Source: audioOnly(t), Target: target, StartMs: 0, EndMs: 2000, Cues: []domain.Cue{{StartMs: 0, EndMs: 1500, Text: "Hola"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	info, err := processor.Probe(context.Background(), target)
	if err != nil || !info.HasVideo || !info.HasAudio || info.Width != 1280 || info.Height != 720 {
		t.Fatalf("an audio-only clip is 1280x720: %+v %v", info, err)
	}
}

func TestRenderClipFailsOnAMissingSource(t *testing.T) {
	err := NewProcessor().RenderClip(context.Background(), domain.ClipRender{Source: "/nonexistent.mp4", Target: filepath.Join(t.TempDir(), "x.mp4"), EndMs: 5000, HasVideo: true, Width: 10, Height: 10})
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestACancelledContextStopsWork(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := NewProcessor().Probe(ctx, video(t)); err == nil {
		t.Fatal("cancelled")
	}
	if _, err := NewProcessor().Waveform(ctx, video(t), 10); err == nil {
		t.Fatal("cancelled")
	}
}
