package anthropic

import (
	"fmt"
	"strings"
	"time"

	"framenotes/api/internal/domain"
)

var (
	laPaz     = time.FixedZone("America/La_Paz", -4*3600)
	weekdays  = []string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}
	monthName = []string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}
)

func spanishDate(at time.Time) string {
	local := at.In(laPaz)
	return fmt.Sprintf("%s %d de %s de %d", weekdays[local.Weekday()], local.Day(), monthName[local.Month()-1], local.Year())
}

func renderDigest(digest domain.MeetingDigest) string {
	var out strings.Builder
	fmt.Fprintf(&out, "# Reunión\nTítulo: %s\nFecha: %s\nDuración: %s\n\n# Hablantes\n", digest.Title, spanishDate(digest.RecordedAt), domain.Clock(digest.DurationMs))
	for _, speaker := range digest.Speakers {
		fmt.Fprintf(&out, "- %s: %s\n", domain.SpeakerMarker(speaker.ID), speaker.Label)
	}
	if len(digest.Scenes) > 0 {
		out.WriteString("\n# Escenas\n")
		for _, scene := range digest.Scenes {
			fmt.Fprintf(&out, "[e%d · %s] %s", scene.ID, domain.Clock(scene.AtMs), scene.Description)
			if scene.VisibleText != "" {
				fmt.Fprintf(&out, " Texto visible: %s", strings.Join(strings.Fields(scene.VisibleText), " / "))
			}
			out.WriteString("\n")
		}
	}
	out.WriteString("\n# Transcripción\n")
	for _, segment := range digest.Segments {
		fmt.Fprintf(&out, "[s%d · %s · %s] %s\n", segment.ID, domain.Clock(segment.AtMs), domain.SpeakerMarker(segment.SpeakerID), segment.Text)
	}
	return out.String()
}

func renderLines(lines []domain.AskLine) string {
	var out strings.Builder
	for _, line := range lines {
		if line.Screen {
			fmt.Fprintf(&out, "[%s · En pantalla] %s\n", domain.Clock(line.AtMs), line.Text)
			continue
		}
		fmt.Fprintf(&out, "[%s · %s] %s\n", domain.Clock(line.AtMs), line.Speaker, line.Text)
	}
	return out.String()
}
