package ffmpeg

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"framenotes/api/internal/domain"
)

const (
	ffmpegBinary  = "ffmpeg"
	ffprobeBinary = "ffprobe"

	maxVideoHeight  = 1080
	maxFrameRate    = 30
	posterWidth     = 640
	h264Codec       = "h264"
	yuv420pFormat   = "yuv420p"
	h264Preset      = "veryfast"
	h264Crf         = "20"
	audioBitrate    = "128k"
	jpegQuality     = "3"
	speechRate      = "16000"
	waveformRate    = 8000
	waveformChunk   = 8
	stderrTailBytes = 600
	partialSuffix   = ".partial"
	directoryMode   = 0o750
	fileMode        = 0o640
	millisPerSecond = 1000
)

var ErrUnreadable = errors.New("file is not a readable video")

type Processor struct{}

func NewProcessor() *Processor {
	return &Processor{}
}

type probeOutput struct {
	Streams []probeStream `json:"streams"`
	Format  probeFormat   `json:"format"`
}

type probeFormat struct {
	Name     string            `json:"format_name"`
	Duration string            `json:"duration"`
	Tags     map[string]string `json:"tags"`
}

type probeStream struct {
	CodecType    string            `json:"codec_type"`
	CodecName    string            `json:"codec_name"`
	PixelFormat  string            `json:"pix_fmt"`
	Width        int               `json:"width"`
	Height       int               `json:"height"`
	RFrameRate   string            `json:"r_frame_rate"`
	AvgFrameRate string            `json:"avg_frame_rate"`
	Duration     string            `json:"duration"`
	Tags         map[string]string `json:"tags"`
	Disposition  map[string]int    `json:"disposition"`
	SideData     []map[string]any  `json:"side_data_list"`
}

func (p *Processor) Probe(ctx context.Context, path string) (domain.MediaInfo, error) {
	if _, err := os.Stat(path); err != nil {
		return domain.MediaInfo{}, fmt.Errorf("probe input: %w", err)
	}
	output, err := execute(ctx, ffprobeBinary, nil,
		"-v", "error",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		path,
	)
	if err != nil {
		if isExit(err) {
			return domain.MediaInfo{}, fmt.Errorf("%w: %v", ErrUnreadable, err)
		}
		return domain.MediaInfo{}, fmt.Errorf("probe: %w", err)
	}
	var parsed probeOutput
	if err := json.Unmarshal(output, &parsed); err != nil {
		return domain.MediaInfo{}, fmt.Errorf("%w: invalid probe output: %v", ErrUnreadable, err)
	}
	info := buildInfo(parsed)
	if info.DurationMs == 0 && (info.HasVideo || info.HasAudio) {
		measured, err := lastPacketEnd(ctx, path)
		if err != nil {
			return domain.MediaInfo{}, err
		}
		info.DurationMs = measured
	}
	return info, nil
}

func lastPacketEnd(ctx context.Context, path string) (int64, error) {
	output, err := execute(ctx, ffprobeBinary, nil,
		"-v", "error",
		"-show_entries", "packet=pts_time,duration_time",
		"-of", "csv=p=0",
		path,
	)
	if err != nil {
		if isExit(err) {
			return 0, fmt.Errorf("%w: %v", ErrUnreadable, err)
		}
		return 0, fmt.Errorf("probe packets: %w", err)
	}
	var end float64
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Split(strings.TrimSpace(line), ",")
		if len(fields) < 1 {
			continue
		}
		start, err := strconv.ParseFloat(fields[0], 64)
		if err != nil {
			continue
		}
		length := 0.0
		if len(fields) > 1 {
			length, _ = strconv.ParseFloat(fields[1], 64)
		}
		end = max(end, start+length)
	}
	return durationMs(strconv.FormatFloat(end, 'f', 6, 64)), nil
}

func buildInfo(parsed probeOutput) domain.MediaInfo {
	info := domain.MediaInfo{Container: parsed.Format.Name, CreationTime: parsed.Format.Tags["creation_time"]}
	var video *probeStream
	for index := range parsed.Streams {
		stream := &parsed.Streams[index]
		switch stream.CodecType {
		case "video":
			if video == nil && stream.Disposition["attached_pic"] != 1 {
				video = stream
			}
		case "audio":
			info.HasAudio = true
		}
	}
	info.DurationMs = durationMs(parsed.Format.Duration)
	if video == nil {
		return info
	}
	info.HasVideo = true
	info.VideoCodec = video.CodecName
	info.PixelFormat = video.PixelFormat
	info.FrameRate = frameRate(video)
	info.Width, info.Height = video.Width, video.Height
	if rotationQuarter(video) {
		info.Width, info.Height = info.Height, info.Width
	}
	if info.DurationMs == 0 {
		info.DurationMs = durationMs(video.Duration)
	}
	return info
}

func durationMs(seconds string) int64 {
	value, err := strconv.ParseFloat(seconds, 64)
	if err != nil || value < 0 {
		return 0
	}
	return int64(value*millisPerSecond + 0.5)
}

func frameRate(stream *probeStream) domain.FrameRate {
	for _, candidate := range []string{stream.AvgFrameRate, stream.RFrameRate} {
		if rate, ok := parseRate(candidate); ok {
			return rate
		}
	}
	return domain.FrameRate{}
}

func rotationQuarter(stream *probeStream) bool {
	degrees := 0.0
	if tag, ok := stream.Tags["rotate"]; ok {
		if value, err := strconv.ParseFloat(tag, 64); err == nil {
			degrees = value
		}
	}
	for _, data := range stream.SideData {
		if value, ok := data["rotation"].(float64); ok {
			degrees = value
		}
	}
	quarters := int(degrees)
	if quarters < 0 {
		quarters = -quarters
	}
	return quarters%180 == 90
}

func (p *Processor) Normalize(ctx context.Context, source, target string, info domain.MediaInfo) error {
	if !info.HasVideo {
		return produce(ctx, target, "mp4", []string{"-i", source, "-map", "0:a:0", "-vn", "-c:a", "aac", "-b:a", audioBitrate, "-movflags", "+faststart"})
	}
	args := []string{"-i", source, "-map", "0:v:0", "-map", "0:a:0?"}
	constant, err := constantFrameRate(ctx, source)
	if err != nil {
		return err
	}
	if canRepackage(info) && constant {
		args = append(args, "-c:v", "copy")
	} else {
		args = append(args,
			"-vf", fmt.Sprintf("scale=-2:'min(%d,trunc(ih/2)*2)'", maxVideoHeight),
			"-c:v", "libx264",
			"-preset", h264Preset,
			"-crf", h264Crf,
			"-pix_fmt", yuv420pFormat,
			"-fps_mode", "cfr",
		)
		if info.FrameRate.Num > 0 && info.FrameRate.Den > 0 {
			args = append(args, "-r", fmt.Sprintf("%d/%d", info.FrameRate.Num, info.FrameRate.Den))
		}
	}
	args = append(args, "-c:a", "aac", "-b:a", audioBitrate, "-movflags", "+faststart")
	return produce(ctx, target, "mp4", args)
}

func constantFrameRate(ctx context.Context, source string) (bool, error) {
	output, err := execute(ctx, ffprobeBinary, nil,
		"-v", "error",
		"-select_streams", "v:0",
		"-print_format", "json",
		"-show_streams",
		source,
	)
	if err != nil {
		return false, fmt.Errorf("probe frame rate: %w", err)
	}
	var parsed probeOutput
	if err := json.Unmarshal(output, &parsed); err != nil || len(parsed.Streams) == 0 {
		return false, fmt.Errorf("%w: invalid probe output", ErrUnreadable)
	}
	stream := parsed.Streams[0]
	base, baseOK := parseRate(stream.RFrameRate)
	average, averageOK := parseRate(stream.AvgFrameRate)
	steady := baseOK && averageOK && int64(base.Num)*int64(average.Den) == int64(average.Num)*int64(base.Den)
	return steady && !rotated(&stream) && base.Num <= maxFrameRate*base.Den, nil
}

func rotated(stream *probeStream) bool {
	if rotationQuarter(stream) {
		return true
	}
	if tag, ok := stream.Tags["rotate"]; ok && tag != "0" {
		return true
	}
	for _, data := range stream.SideData {
		if value, ok := data["rotation"].(float64); ok && value != 0 {
			return true
		}
	}
	return false
}

func parseRate(value string) (domain.FrameRate, bool) {
	numerator, denominator, found := strings.Cut(value, "/")
	if !found {
		return domain.FrameRate{}, false
	}
	num, numErr := strconv.Atoi(numerator)
	den, denErr := strconv.Atoi(denominator)
	if numErr != nil || denErr != nil || num <= 0 || den <= 0 {
		return domain.FrameRate{}, false
	}
	return domain.FrameRate{Num: num, Den: den}, true
}

func canRepackage(info domain.MediaInfo) bool {
	return info.VideoCodec == h264Codec && info.PixelFormat == yuv420pFormat && info.Height <= maxVideoHeight
}

func (p *Processor) Poster(ctx context.Context, video, target string, atMs int64) error {
	return extractFrame(ctx, video, target, atMs, fmt.Sprintf("scale='min(%d,iw)':-2", posterWidth))
}

func (p *Processor) Frame(ctx context.Context, video string, atMs int64, width int, target string) error {
	return extractFrame(ctx, video, target, atMs, fmt.Sprintf("scale='min(%d,iw)':-2", width))
}

func extractFrame(ctx context.Context, video, target string, atMs int64, filter string) error {
	if atMs < 0 {
		return fmt.Errorf("extract frame: negative position %d", atMs)
	}
	args := []string{"-ss", seconds(atMs), "-i", video, "-map", "0:v:0", "-frames:v", "1"}
	if filter != "" {
		args = append(args, "-vf", filter)
	}
	args = append(args, "-q:v", jpegQuality)
	return produce(ctx, target, "mjpeg", args)
}

func (p *Processor) ExtractAudio(ctx context.Context, video, target string) error {
	return produce(ctx, target, "wav", []string{
		"-i", video,
		"-map", "0:a:0",
		"-vn",
		"-ac", "1",
		"-ar", speechRate,
		"-c:a", "pcm_s16le",
	})
}

func (p *Processor) Waveform(ctx context.Context, video string, peaks int) ([]float64, error) {
	if peaks <= 0 {
		return nil, fmt.Errorf("waveform: peaks must be positive, got %d", peaks)
	}
	info, err := p.Probe(ctx, video)
	if err != nil {
		return nil, fmt.Errorf("waveform: %w", err)
	}
	if !info.HasAudio {
		return make([]float64, peaks), nil
	}
	command := exec.CommandContext(ctx, ffmpegBinary,
		"-nostdin", "-hide_banner", "-loglevel", "error",
		"-i", video,
		"-map", "0:a:0",
		"-vn",
		"-ac", "1",
		"-ar", strconv.Itoa(waveformRate),
		"-f", "s16le",
		"pipe:1",
	)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	pipe, err := command.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("waveform pipe: %w", err)
	}
	if err := command.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", ffmpegBinary, err)
	}
	chunks, readErr := readChunkPeaks(pipe)
	if readErr != nil {
		_ = command.Process.Kill()
	}
	waitErr := command.Wait()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if readErr != nil {
		return nil, fmt.Errorf("read waveform: %w", readErr)
	}
	if waitErr != nil {
		return nil, fmt.Errorf("%s: %w: %s", ffmpegBinary, waitErr, tail(stderr.Bytes()))
	}
	return normalizePeaks(chunks, peaks), nil
}

func readChunkPeaks(reader io.Reader) ([]uint16, error) {
	buffered := bufio.NewReaderSize(reader, 1<<16)
	block := make([]byte, waveformChunk*2)
	var chunks []uint16
	for {
		count, err := io.ReadFull(buffered, block)
		if count >= 2 {
			chunks = append(chunks, blockPeak(block[:count-count%2]))
		}
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return chunks, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

func blockPeak(block []byte) uint16 {
	var peak uint16
	for offset := 0; offset+1 < len(block); offset += 2 {
		sample := int32(int16(binary.LittleEndian.Uint16(block[offset:])))
		if sample < 0 {
			sample = -sample
		}
		if uint16(sample) > peak {
			peak = uint16(sample)
		}
	}
	return peak
}

func normalizePeaks(chunks []uint16, peaks int) []float64 {
	result := make([]float64, peaks)
	if len(chunks) == 0 {
		return result
	}
	var loudest uint16
	for index := range result {
		start := index * len(chunks) / peaks
		end := max((index+1)*len(chunks)/peaks, start+1)
		var peak uint16
		for _, value := range chunks[start:min(end, len(chunks))] {
			peak = max(peak, value)
		}
		result[index] = float64(peak)
		loudest = max(loudest, peak)
	}
	if loudest == 0 {
		return result
	}
	for index := range result {
		result[index] /= float64(loudest)
	}
	return result
}

func produce(ctx context.Context, target, format string, args []string) error {
	if err := os.MkdirAll(filepath.Dir(target), directoryMode); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	placeholder, err := os.CreateTemp(filepath.Dir(target), filepath.Base(target)+".*"+partialSuffix)
	if err != nil {
		return fmt.Errorf("create partial output: %w", err)
	}
	partial := placeholder.Name()
	defer func() { _ = os.Remove(partial) }()
	if err := placeholder.Close(); err != nil {
		return fmt.Errorf("close partial output: %w", err)
	}
	full := append(args, "-f", format, partial)
	if _, err := execute(ctx, ffmpegBinary, []string{"-nostdin", "-hide_banner", "-loglevel", "error", "-y"}, full...); err != nil {
		return fmt.Errorf("%s: %w", ffmpegBinary, err)
	}
	info, err := os.Stat(partial)
	if err != nil || info.Size() == 0 {
		return fmt.Errorf("%s produced no output for %s", ffmpegBinary, filepath.Base(target))
	}
	if err := os.Chmod(partial, fileMode); err != nil {
		return fmt.Errorf("set output permissions: %w", err)
	}
	if err := os.Rename(partial, target); err != nil {
		return fmt.Errorf("commit output: %w", err)
	}
	return nil
}

type exitError struct {
	cause  error
	stderr string
}

func (e *exitError) Error() string {
	return fmt.Sprintf("%v: %s", e.cause, e.stderr)
}

func (e *exitError) Unwrap() error {
	return e.cause
}

func isExit(err error) bool {
	var failure *exitError
	return errors.As(err, &failure)
}

func execute(ctx context.Context, binary string, prefix []string, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, binary, append(append([]string{}, prefix...), args...)...)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return nil, &exitError{cause: err, stderr: tail(stderr.Bytes())}
	}
	if err != nil {
		return nil, fmt.Errorf("run %s: %w", binary, err)
	}
	return stdout.Bytes(), nil
}

func tail(output []byte) string {
	text := strings.TrimSpace(string(output))
	if len(text) > stderrTailBytes {
		text = text[len(text)-stderrTailBytes:]
	}
	return text
}

func seconds(atMs int64) string {
	return strconv.FormatFloat(float64(atMs)/millisPerSecond, 'f', 3, 64)
}
