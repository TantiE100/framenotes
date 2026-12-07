package ffmpeg

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"framenotes/api/internal/domain"
)

const (
	subtitleFont        = "DejaVu Sans"
	subtitleFontRatio   = 0.055
	audioClipWidth      = 1280
	audioClipHeight     = 720
	audioClipBackground = "FAF8F4"
	audioClipWave       = "2F4BD8"
	clipFrameRate       = 30
)

func (p *Processor) RenderClip(ctx context.Context, render domain.ClipRender) error {
	width, height := render.Width, render.Height
	if !render.HasVideo {
		width, height = audioClipWidth, audioClipHeight
	}
	directory, err := os.MkdirTemp("", "clip-")
	if err != nil {
		return fmt.Errorf("create clip directory: %w", err)
	}
	defer func() { _ = os.RemoveAll(directory) }()
	subtitles := filepath.Join(directory, "subtitles.ass")
	if err := os.WriteFile(subtitles, []byte(Subtitles(render.Cues, width, height)), fileMode); err != nil {
		return fmt.Errorf("write subtitles: %w", err)
	}
	span := seconds(render.EndMs - render.StartMs)
	subtitleFilter := "ass=" + escapeFilterPath(subtitles)
	args := []string{"-ss", seconds(render.StartMs), "-i", render.Source, "-t", span}
	if render.HasVideo {
		args = append(args,
			"-map", "0:v:0", "-map", "0:a:0?",
			"-vf", subtitleFilter,
			"-r", fmt.Sprint(clipFrameRate),
		)
	} else {
		graph := fmt.Sprintf("color=c=0x%s:s=%dx%d:r=%d[background];[0:a]showwaves=s=%dx%d:mode=cline:colors=0x%s:draw=full:r=%d,format=rgba[wave];[background][wave]overlay=format=auto,%s,format=yuv420p[video]",
			audioClipBackground, width, height, clipFrameRate, width, height/2, audioClipWave, clipFrameRate, subtitleFilter)
		args = append(args, "-filter_complex", graph, "-map", "[video]", "-map", "0:a:0")
	}
	args = append(args,
		"-c:v", "libx264", "-preset", h264Preset, "-crf", h264Crf, "-pix_fmt", yuv420pFormat,
		"-c:a", "aac", "-b:a", audioBitrate, "-movflags", "+faststart", "-shortest",
	)
	return produce(ctx, render.Target, "mp4", args)
}

func escapeFilterPath(path string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `:`, `\:`, `'`, `\'`)
	return replacer.Replace(path)
}

func Subtitles(cues []domain.Cue, width, height int) string {
	font := int(float64(min(width, height))*subtitleFontRatio + 0.5)
	outline := max(2, font/8)
	var script strings.Builder
	script.WriteString("[Script Info]\nScriptType: v4.00+\n")
	fmt.Fprintf(&script, "PlayResX: %d\nPlayResY: %d\nWrapStyle: 0\n\n", width, height)
	script.WriteString("[V4+ Styles]\nFormat: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding\n")
	fmt.Fprintf(&script, "Style: Default,%s,%d,&H00FFFFFF,&H00FFFFFF,&H00000000,&H99000000,1,0,0,0,100,100,0,0,3,%d,0,2,%d,%d,%d,1\n\n",
		subtitleFont, font, outline, width/12, width/12, height/14)
	script.WriteString("[Events]\nFormat: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\n")
	for _, cue := range cues {
		fmt.Fprintf(&script, "Dialogue: 0,%s,%s,Default,,0,0,0,,%s\n", assTime(cue.StartMs), assTime(cue.EndMs), escapeText(cue.Text))
	}
	return script.String()
}

func assTime(ms int64) string {
	ms = max(ms, 0)
	return fmt.Sprintf("%d:%02d:%02d.%02d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000/10)
}

func escapeText(text string) string {
	return strings.NewReplacer(`\`, `\\`, "{", `\{`, "}", `\}`, "\n", " ").Replace(text)
}
