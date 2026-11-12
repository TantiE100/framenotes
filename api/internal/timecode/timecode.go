package timecode

import "fmt"

func Format(frame, fps int) string {
	if fps <= 0 {
		fps = 24
	}
	frames := frame % fps
	total := frame / fps
	return fmt.Sprintf("%02d:%02d:%02d:%02d", total/3600, total/60%60, total%60, frames)
}
