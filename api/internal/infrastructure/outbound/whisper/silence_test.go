package whisper

import (
	"os/exec"
	"testing"
)

func writeSilence(t *testing.T, path string) {
	t.Helper()
	output, err := exec.Command("ffmpeg", "-v", "error", "-y",
		"-f", "lavfi", "-i", "anullsrc=r=16000:cl=mono", "-t", "3",
		"-c:a", "pcm_s16le", path).CombinedOutput()
	if err != nil {
		t.Fatalf("generate silence: %v: %s", err, output)
	}
}
