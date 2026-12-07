package ffmpeg

import (
	"bytes"
	"context"
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

var _ ports.MediaProcessor = (*Processor)(nil)

const (
	clipSeconds = 3
	speechFile  = "../../../../testdata/speech.wav"
)

type fixtures struct {
	landscape  string
	vertical   string
	small      string
	rotated    string
	silent     string
	prores     string
	halfSilent string
	speech     string
	garbage    string
	truncated  string
	text       string
}

var shared fixtures

func TestMain(m *testing.M) {
	directory, err := os.MkdirTemp("", "ffmpeg-fixtures-")
	if err != nil {
		panic(err)
	}
	shared = buildFixtures(directory)
	code := m.Run()
	_ = os.RemoveAll(directory)
	os.Exit(code)
}

func generate(directory, name string, args ...string) string {
	path := filepath.Join(directory, name)
	full := append([]string{"-v", "error", "-y"}, args...)
	full = append(full, path)
	if output, err := exec.Command("ffmpeg", full...).CombinedOutput(); err != nil {
		panic("generate " + name + ": " + err.Error() + ": " + string(output))
	}
	return path
}

func video(size, rate string) []string {
	return []string{"-f", "lavfi", "-i", "testsrc2=size=" + size + ":rate=" + rate + ":duration=" + strconv.Itoa(clipSeconds)}
}

func tone() []string {
	return []string{"-f", "lavfi", "-i", "sine=frequency=440:duration=" + strconv.Itoa(clipSeconds)}
}

func buildFixtures(directory string) fixtures {
	h264 := []string{"-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac"}
	var f fixtures
	f.landscape = generate(directory, "landscape.mp4", append(append(append(video("1280x720", "25"), tone()...), h264...), "-shortest")...)
	f.vertical = generate(directory, "vertical.mp4", append(append(append(video("720x1280", "30"), tone()...), h264...), "-shortest")...)
	f.small = generate(directory, "small.mp4", append(append(video("360x640", "24"), h264...), "-an")...)
	f.silent = generate(directory, "silent.mp4", append(append(video("640x360", "30000/1001"), h264...), "-an")...)
	f.prores = generate(directory, "prores.mov", append(append(video("640x360", "25"), tone()...), "-c:v", "prores_ks", "-profile:v", "3", "-c:a", "pcm_s16le", "-shortest")...)
	f.halfSilent = generate(directory, "half.mp4", append(append(append(video("640x360", "25"), tone()...), "-af", "volume=enable='gte(t,1.5)':volume=0"), append(h264, "-shortest")...)...)
	f.rotated = generate(directory, "rotated.mp4", "-display_rotation:v:0", "90", "-i", f.silent, "-c", "copy")
	f.speech = generate(directory, "speech.mp4", append(append(video("640x360", "25"), "-i", speechFile), append(h264, "-shortest")...)...)

	content, err := os.ReadFile(f.landscape)
	if err != nil {
		panic(err)
	}
	f.truncated = filepath.Join(directory, "truncated.mp4")
	must(os.WriteFile(f.truncated, content[:2048], 0o600))
	f.garbage = filepath.Join(directory, "garbage.mp4")
	must(os.WriteFile(f.garbage, bytes.Repeat([]byte{0x13, 0x37, 0xAB, 0x00}, 4096), 0o600))
	f.text = filepath.Join(directory, "notes.mov")
	must(os.WriteFile(f.text, []byte("this is not a video"), 0o600))
	return f
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func probe(t *testing.T, path string) domain.MediaInfo {
	t.Helper()
	info, err := NewProcessor().Probe(context.Background(), path)
	if err != nil {
		t.Fatalf("probe %s: %v", filepath.Base(path), err)
	}
	return info
}

func videoPacketBytes(t *testing.T, path string) int64 {
	t.Helper()
	output, err := exec.Command("ffprobe", "-v", "error", "-select_streams", "v:0",
		"-show_entries", "packet=size", "-of", "csv=p=0", path).Output()
	if err != nil {
		t.Fatalf("ffprobe packets: %v", err)
	}
	var total int64
	for _, line := range strings.Fields(string(output)) {
		size, err := strconv.ParseInt(strings.TrimSuffix(line, ","), 10, 64)
		if err != nil {
			t.Fatalf("packet size %q: %v", line, err)
		}
		total += size
	}
	return total
}

func TestProbeLandscapeWithAudio(t *testing.T) {
	info := probe(t, shared.landscape)

	if !strings.Contains(info.Container, "mp4") {
		t.Errorf("container %q", info.Container)
	}
	if info.VideoCodec != "h264" || info.PixelFormat != "yuv420p" {
		t.Errorf("codec %s pixel format %s", info.VideoCodec, info.PixelFormat)
	}
	if info.Width != 1280 || info.Height != 720 {
		t.Errorf("size %dx%d", info.Width, info.Height)
	}
	if info.FrameRate != (domain.FrameRate{Num: 25, Den: 1}) {
		t.Errorf("frame rate %+v", info.FrameRate)
	}
	if info.DurationMs < 2900 || info.DurationMs > 3200 {
		t.Errorf("duration %d", info.DurationMs)
	}
	if !info.HasVideo || !info.HasAudio {
		t.Errorf("has video %v has audio %v", info.HasVideo, info.HasAudio)
	}
}

func TestProbeFractionalFrameRateAndNoAudio(t *testing.T) {
	info := probe(t, shared.silent)

	if info.FrameRate != (domain.FrameRate{Num: 30000, Den: 1001}) {
		t.Errorf("frame rate %+v", info.FrameRate)
	}
	if info.HasAudio {
		t.Error("silent video reports audio")
	}
}

func TestProbeAppliesRotationMetadata(t *testing.T) {
	info := probe(t, shared.rotated)

	if info.Width != 360 || info.Height != 640 {
		t.Errorf("size %dx%d, want 360x640", info.Width, info.Height)
	}
}

func TestProbeMov(t *testing.T) {
	info := probe(t, shared.prores)

	if info.VideoCodec != "prores" || !info.HasAudio {
		t.Errorf("%+v", info)
	}
	if !strings.Contains(info.Container, "mov") {
		t.Errorf("container %q", info.Container)
	}
}

func TestProbeAudioOnlyFileHasNoVideo(t *testing.T) {
	info := probe(t, speechFile)

	if info.HasVideo || !info.HasAudio {
		t.Errorf("%+v", info)
	}
	if info.DurationMs < 4000 {
		t.Errorf("duration %d", info.DurationMs)
	}
}

func TestProbeUnreadableFiles(t *testing.T) {
	for name, path := range map[string]string{
		"garbage":   shared.garbage,
		"truncated": shared.truncated,
		"text":      shared.text,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := NewProcessor().Probe(context.Background(), path)
			if !errors.Is(err, ErrUnreadable) {
				t.Fatalf("got %v, want ErrUnreadable", err)
			}
		})
	}
}

func TestProbeMissingFileIsNotUnreadable(t *testing.T) {
	_, err := NewProcessor().Probe(context.Background(), filepath.Join(t.TempDir(), "missing.mp4"))

	if err == nil || errors.Is(err, ErrUnreadable) {
		t.Fatalf("got %v", err)
	}
}

func TestNormalizeRepackagesCompatibleVideoWithoutReencoding(t *testing.T) {
	processor := NewProcessor()
	info := probe(t, shared.landscape)
	target := filepath.Join(t.TempDir(), "video.mp4")

	if err := processor.Normalize(context.Background(), shared.landscape, target, info); err != nil {
		t.Fatal(err)
	}

	got := probe(t, target)
	if got.VideoCodec != "h264" || got.PixelFormat != "yuv420p" || got.Width != 1280 || got.Height != 720 {
		t.Errorf("%+v", got)
	}
	if !got.HasAudio {
		t.Error("audio lost")
	}
	if got.FrameRate != info.FrameRate {
		t.Errorf("frame rate %+v, want %+v", got.FrameRate, info.FrameRate)
	}
	if videoPacketBytes(t, target) != videoPacketBytes(t, shared.landscape) {
		t.Error("video packets changed: the stream was re-encoded")
	}
}

func TestNormalizePlacesIndexAtTheStart(t *testing.T) {
	info := probe(t, shared.landscape)
	target := filepath.Join(t.TempDir(), "video.mp4")
	if err := NewProcessor().Normalize(context.Background(), shared.landscape, target, info); err != nil {
		t.Fatal(err)
	}

	content, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Index(content, []byte("moov")) > bytes.Index(content, []byte("mdat")) {
		t.Error("moov box is after mdat: faststart missing")
	}
}

func TestNormalizeReencodesProResToH264(t *testing.T) {
	info := probe(t, shared.prores)
	target := filepath.Join(t.TempDir(), "video.mp4")

	if err := NewProcessor().Normalize(context.Background(), shared.prores, target, info); err != nil {
		t.Fatal(err)
	}

	got := probe(t, target)
	if got.VideoCodec != "h264" || got.PixelFormat != "yuv420p" {
		t.Errorf("%+v", got)
	}
	if got.Width != 640 || got.Height != 360 || !got.HasAudio {
		t.Errorf("%+v", got)
	}
	if got.FrameRate != info.FrameRate {
		t.Errorf("frame rate %+v, want %+v", got.FrameRate, info.FrameRate)
	}
	if math.Abs(float64(got.DurationMs-info.DurationMs)) > 150 {
		t.Errorf("duration %d vs %d", got.DurationMs, info.DurationMs)
	}
}

func TestNormalizeDownscalesTallVideoKeepingAspectRatio(t *testing.T) {
	info := probe(t, shared.vertical)
	target := filepath.Join(t.TempDir(), "video.mp4")

	if err := NewProcessor().Normalize(context.Background(), shared.vertical, target, info); err != nil {
		t.Fatal(err)
	}

	got := probe(t, target)
	if got.Height != 1080 || got.Width%2 != 0 {
		t.Errorf("size %dx%d", got.Width, got.Height)
	}
	original := float64(info.Width) / float64(info.Height)
	if math.Abs(float64(got.Width)/float64(got.Height)-original) > 0.01 {
		t.Errorf("aspect ratio %d/%d differs from %.4f", got.Width, got.Height, original)
	}
	if got.VideoCodec != "h264" || got.FrameRate != info.FrameRate {
		t.Errorf("%+v", got)
	}
}

func TestNormalizeKeepsSmallVerticalVideoWithoutAudio(t *testing.T) {
	info := probe(t, shared.small)
	target := filepath.Join(t.TempDir(), "video.mp4")

	if err := NewProcessor().Normalize(context.Background(), shared.small, target, info); err != nil {
		t.Fatal(err)
	}

	got := probe(t, target)
	if got.Width != 360 || got.Height != 640 {
		t.Errorf("size %dx%d", got.Width, got.Height)
	}
	if got.HasAudio {
		t.Error("audio appeared in a silent video")
	}
	if videoPacketBytes(t, target) != videoPacketBytes(t, shared.small) {
		t.Error("compatible video was re-encoded")
	}
}

func TestNormalizeRotatedVideoKeepsOrientation(t *testing.T) {
	info := probe(t, shared.rotated)
	target := filepath.Join(t.TempDir(), "video.mp4")

	if err := NewProcessor().Normalize(context.Background(), shared.rotated, target, info); err != nil {
		t.Fatal(err)
	}

	got := probe(t, target)
	if got.Width != 360 || got.Height != 640 {
		t.Errorf("size %dx%d", got.Width, got.Height)
	}
}

func TestNormalizeReencodesWhenPixelFormatIsNotYuv420p(t *testing.T) {
	info := probe(t, shared.silent)
	info.PixelFormat = "yuv444p"
	target := filepath.Join(t.TempDir(), "video.mp4")

	if err := NewProcessor().Normalize(context.Background(), shared.silent, target, info); err != nil {
		t.Fatal(err)
	}

	if videoPacketBytes(t, target) == videoPacketBytes(t, shared.silent) {
		t.Error("expected a re-encode")
	}
	if got := probe(t, target); got.PixelFormat != "yuv420p" {
		t.Errorf("pixel format %s", got.PixelFormat)
	}
}

func TestNormalizeReencodesVariableFrameRateToConstant(t *testing.T) {
	variable := generate(t.TempDir(), "variable.mp4", append(video("640x360", "30"),
		"-vf", "setpts='if(lt(N,30),N/(30*TB),(N+30)/(30*TB))'", "-fps_mode", "vfr", "-c:v", "libx264", "-pix_fmt", "yuv420p")...)
	info := probe(t, variable)
	target := filepath.Join(t.TempDir(), "video.mp4")

	if err := NewProcessor().Normalize(context.Background(), variable, target, info); err != nil {
		t.Fatal(err)
	}

	if videoPacketBytes(t, target) == videoPacketBytes(t, variable) {
		t.Error("expected a re-encode")
	}
	constant, err := constantFrameRate(context.Background(), target)
	if err != nil {
		t.Fatal(err)
	}
	if !constant {
		t.Error("expected a constant frame rate")
	}
}

func TestNormalizeWithoutKnownFrameRateStillWorks(t *testing.T) {
	info := probe(t, shared.prores)
	info.FrameRate = domain.FrameRate{}
	target := filepath.Join(t.TempDir(), "video.mp4")

	if err := NewProcessor().Normalize(context.Background(), shared.prores, target, info); err != nil {
		t.Fatal(err)
	}
}

func TestNormalizeFailureLeavesNoFiles(t *testing.T) {
	directory := t.TempDir()
	target := filepath.Join(directory, "video.mp4")

	err := NewProcessor().Normalize(context.Background(), shared.garbage, target, domain.MediaInfo{})

	if err == nil {
		t.Fatal("expected an error")
	}
	entries, _ := os.ReadDir(directory)
	if len(entries) != 0 {
		t.Errorf("leftover files: %v", entries)
	}
}

func TestNormalizeCreatesTargetDirectory(t *testing.T) {
	info := probe(t, shared.small)
	target := filepath.Join(t.TempDir(), "versions", "1", "video.mp4")

	if err := NewProcessor().Normalize(context.Background(), shared.small, target, info); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatal(err)
	}
}

func jpegSize(t *testing.T, path string) (int, int) {
	t.Helper()
	info := probe(t, path)
	if info.VideoCodec != "mjpeg" {
		t.Fatalf("%s codec %s", filepath.Base(path), info.VideoCodec)
	}
	return info.Width, info.Height
}

func TestPosterIsAJpegOfTheVideoSize(t *testing.T) {
	target := filepath.Join(t.TempDir(), "poster.jpg")

	if err := NewProcessor().Poster(context.Background(), shared.landscape, target, 300); err != nil {
		t.Fatal(err)
	}

	if width, height := jpegSize(t, target); width != 1280 || height != 720 {
		t.Errorf("size %dx%d", width, height)
	}
	content, _ := os.ReadFile(target)
	if !bytes.HasPrefix(content, []byte{0xFF, 0xD8, 0xFF}) {
		t.Error("not a JPEG")
	}
}

func TestPosterKeepsVerticalProportion(t *testing.T) {
	target := filepath.Join(t.TempDir(), "poster.jpg")

	if err := NewProcessor().Poster(context.Background(), shared.small, target, 0); err != nil {
		t.Fatal(err)
	}

	if width, height := jpegSize(t, target); width != 360 || height != 640 {
		t.Errorf("size %dx%d", width, height)
	}
}

func TestFrameIsLimitedTo1280WideAndTimeAccurate(t *testing.T) {
	processor := NewProcessor()
	directory := t.TempDir()
	wide := filepath.Join(directory, "frames", "1000.jpg")
	other := filepath.Join(directory, "frames", "2000.jpg")
	bigger := generate(directory, "wide.mp4", append(video("1920x1080", "25"), "-c:v", "libx264", "-pix_fmt", "yuv420p")...)

	if err := processor.Frame(context.Background(), bigger, 1000, wide); err != nil {
		t.Fatal(err)
	}
	if err := processor.Frame(context.Background(), bigger, 2000, other); err != nil {
		t.Fatal(err)
	}

	if width, height := jpegSize(t, wide); width != 1280 || height != 720 {
		t.Errorf("size %dx%d", width, height)
	}
	first, _ := os.ReadFile(wide)
	second, _ := os.ReadFile(other)
	if bytes.Equal(first, second) {
		t.Error("frames at different times are identical")
	}
}

func TestFrameDoesNotUpscaleSmallVideos(t *testing.T) {
	target := filepath.Join(t.TempDir(), "frame.jpg")

	if err := NewProcessor().Frame(context.Background(), shared.small, 500, target); err != nil {
		t.Fatal(err)
	}

	if width, height := jpegSize(t, target); width != 360 || height != 640 {
		t.Errorf("size %dx%d", width, height)
	}
}

func TestFrameAtTheSameTimeIsDeterministic(t *testing.T) {
	directory := t.TempDir()
	first := filepath.Join(directory, "a.jpg")
	second := filepath.Join(directory, "b.jpg")
	processor := NewProcessor()

	if err := processor.Frame(context.Background(), shared.landscape, 1480, first); err != nil {
		t.Fatal(err)
	}
	if err := processor.Frame(context.Background(), shared.landscape, 1480, second); err != nil {
		t.Fatal(err)
	}

	a, _ := os.ReadFile(first)
	b, _ := os.ReadFile(second)
	if !bytes.Equal(a, b) {
		t.Error("the same position produced different frames")
	}
}

func TestFrameToTheSameTargetConcurrently(t *testing.T) {
	target := filepath.Join(t.TempDir(), "frames", "2000.jpg")
	errs := make(chan error, 4)
	for range 4 {
		go func() { errs <- NewProcessor().Frame(context.Background(), shared.landscape, 2000, target) }()
	}
	for range 4 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(filepath.Dir(target))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "2000.jpg" {
		t.Errorf("unexpected files %v", entries)
	}
}

func TestFrameBeyondTheEndFails(t *testing.T) {
	directory := t.TempDir()
	target := filepath.Join(directory, "frame.jpg")

	err := NewProcessor().Frame(context.Background(), shared.landscape, 60000, target)

	if err == nil {
		t.Fatal("expected an error")
	}
	entries, _ := os.ReadDir(directory)
	if len(entries) != 0 {
		t.Errorf("leftover files: %v", entries)
	}
}

func TestFrameRejectsNegativePosition(t *testing.T) {
	if err := NewProcessor().Frame(context.Background(), shared.landscape, -1, filepath.Join(t.TempDir(), "x.jpg")); err == nil {
		t.Fatal("expected an error")
	}
}

func TestWaveformOfContinuousToneIsFlatAndNormalized(t *testing.T) {
	peaks, err := NewProcessor().Waveform(context.Background(), shared.landscape, 1000)
	if err != nil {
		t.Fatal(err)
	}

	if len(peaks) != 1000 {
		t.Fatalf("length %d", len(peaks))
	}
	var loudest float64
	for index, peak := range peaks {
		if peak < 0 || peak > 1 {
			t.Fatalf("peak %d out of range: %v", index, peak)
		}
		loudest = math.Max(loudest, peak)
	}
	if loudest != 1 {
		t.Errorf("loudest peak %v, want 1", loudest)
	}
	for _, peak := range peaks[100:900] {
		if peak < 0.8 {
			t.Fatalf("tone has a quiet peak: %v", peak)
		}
	}
}

func TestWaveformShowsSilence(t *testing.T) {
	peaks, err := NewProcessor().Waveform(context.Background(), shared.halfSilent, 100)
	if err != nil {
		t.Fatal(err)
	}

	for _, peak := range peaks[5:45] {
		if peak < 0.8 {
			t.Fatalf("expected sound in the first half, got %v", peak)
		}
	}
	for _, peak := range peaks[55:95] {
		if peak > 0.05 {
			t.Fatalf("expected silence in the second half, got %v", peak)
		}
	}
}

func TestWaveformWithoutAudioIsAllZeros(t *testing.T) {
	peaks, err := NewProcessor().Waveform(context.Background(), shared.small, 1000)
	if err != nil {
		t.Fatal(err)
	}

	if len(peaks) != 1000 {
		t.Fatalf("length %d", len(peaks))
	}
	for index, peak := range peaks {
		if peak != 0 {
			t.Fatalf("peak %d is %v", index, peak)
		}
	}
}

func TestWaveformRejectsInvalidInput(t *testing.T) {
	processor := NewProcessor()
	if _, err := processor.Waveform(context.Background(), shared.landscape, 0); err == nil {
		t.Error("expected an error for zero peaks")
	}
	if _, err := processor.Waveform(context.Background(), shared.garbage, 10); err == nil {
		t.Error("expected an error for a damaged file")
	}
}

func TestWaveformHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := NewProcessor().Waveform(ctx, shared.landscape, 10); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}

func TestNormalizePeaksHandlesFewerChunksThanPeaks(t *testing.T) {
	peaks := normalizePeaks([]uint16{10, 20}, 4)

	want := []float64{0.5, 0.5, 1, 1}
	for index := range want {
		if peaks[index] != want[index] {
			t.Errorf("peaks %v, want %v", peaks, want)
			break
		}
	}
}

func TestBlockPeakUsesAbsoluteValueIncludingMinimum(t *testing.T) {
	if got := blockPeak([]byte{0x00, 0x80, 0x01, 0x00}); got != 32768 {
		t.Errorf("got %d", got)
	}
}

func TestExtractAudioProducesSixteenKilohertzMonoWav(t *testing.T) {
	target := filepath.Join(t.TempDir(), "audio.wav")

	if err := NewProcessor().ExtractAudio(context.Background(), shared.landscape, target); err != nil {
		t.Fatal(err)
	}

	output, err := exec.Command("ffprobe", "-v", "error", "-select_streams", "a:0",
		"-show_entries", "stream=codec_name,sample_rate,channels", "-of", "csv=p=0", target).Output()
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(output)); got != "pcm_s16le,16000,1" {
		t.Errorf("got %q", got)
	}
}

func TestExtractAudioFailsWithoutAudioTrack(t *testing.T) {
	directory := t.TempDir()
	target := filepath.Join(directory, "audio.wav")

	if err := NewProcessor().ExtractAudio(context.Background(), shared.small, target); err == nil {
		t.Fatal("expected an error")
	}
	entries, _ := os.ReadDir(directory)
	if len(entries) != 0 {
		t.Errorf("leftover files: %v", entries)
	}
}

func TestCommandsHonorCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	processor := NewProcessor()
	directory := t.TempDir()

	if _, err := processor.Probe(ctx, shared.landscape); !errors.Is(err, context.Canceled) {
		t.Errorf("probe: %v", err)
	}
	if err := processor.Poster(ctx, shared.landscape, filepath.Join(directory, "p.jpg"), 0); !errors.Is(err, context.Canceled) {
		t.Errorf("poster: %v", err)
	}
}

func TestCommandsFailWhenBinaryIsMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	processor := NewProcessor()

	_, err := processor.Probe(context.Background(), shared.landscape)
	if err == nil || errors.Is(err, ErrUnreadable) {
		t.Errorf("probe: %v", err)
	}
	if err := processor.Poster(context.Background(), shared.landscape, filepath.Join(t.TempDir(), "p.jpg"), 0); err == nil {
		t.Error("poster: expected an error")
	}
	if _, err := processor.Waveform(context.Background(), shared.landscape, 10); err == nil {
		t.Error("waveform: expected an error")
	}
}

func TestProbeTimesOutWithDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	time.Sleep(time.Millisecond)

	if _, err := NewProcessor().Probe(ctx, shared.landscape); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v", err)
	}
}
