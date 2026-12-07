package anthropic

import (
	"fmt"
	"strings"

	"framenotes/api/internal/domain"
)

const dateLayout = "2006-01-02"

var projectStatusLabels = map[domain.ProjectStatus]string{
	domain.ProjectStatusNoVersions:       "sin versiones",
	domain.ProjectStatusProcessing:       "procesando",
	domain.ProjectStatusInReview:         "en revisión",
	domain.ProjectStatusChangesRequested: "cambios pedidos",
	domain.ProjectStatusApproved:         "aprobado",
}

var versionStatusLabels = map[domain.VersionStatus]string{
	domain.VersionStatusProcessing: "procesando",
	domain.VersionStatusReady:      "lista",
	domain.VersionStatusFailed:     "fallida",
}

var taskStatusLabels = map[domain.TaskStatus]string{
	domain.TaskStatusOpen:   "abierta",
	domain.TaskStatusClosed: "cerrada",
}

var verdictLabels = map[domain.Verdict]string{
	domain.VerdictResolved:    "resuelta",
	domain.VerdictUnresolved:  "no resuelta",
	domain.VerdictUnconfirmed: "sin confirmar",
}

var confirmationLabels = map[domain.Confirmation]string{
	domain.ConfirmationClosed:   "el cliente la cerró",
	domain.ConfirmationReopened: "el cliente la reabrió",
}

func label[K comparable](labels map[K]string, key K, fallback string) string {
	if text, ok := labels[key]; ok {
		return text
	}
	return fallback
}

func digestText(digest domain.ProjectDigest) string {
	numbers := make(map[int64]int, len(digest.Versions))
	for _, entry := range digest.Versions {
		numbers[entry.Version.ID] = entry.Version.Number
	}

	var out strings.Builder
	fmt.Fprintf(&out, "# Proyecto\nNombre: %s\nCliente: %s\nEstado: %s\n",
		digest.Project.Name, digest.Project.Client, label(projectStatusLabels, digest.Status, string(digest.Status)))

	if len(digest.Versions) == 0 {
		out.WriteString("\nEl proyecto todavía no tiene versiones.\n")
	}
	for _, entry := range digest.Versions {
		writeVersion(&out, entry)
	}
	writeTasks(&out, digest.Tasks, numbers)
	return out.String()
}

func writeVersion(out *strings.Builder, entry domain.VersionDigest) {
	version := entry.Version
	fmt.Fprintf(out, "\n# Versión %d\nEstado: %s\n", version.Number, label(versionStatusLabels, version.Status, string(version.Status)))
	if version.Status == domain.VersionStatusFailed && version.Failure != "" {
		fmt.Fprintf(out, "Motivo del fallo: %s\n", version.Failure)
	}
	if version.Media.DurationMs > 0 {
		fmt.Fprintf(out, "Duración: %s\n", clock(version.Media.DurationMs))
	}
	switch version.Decision {
	case domain.DecisionChangesRequested:
		fmt.Fprintf(out, "Decisión del cliente: pidió cambios%s\n", decisionDetail(version))
	case domain.DecisionApproved:
		fmt.Fprintf(out, "Decisión del cliente: aprobó%s\n", decisionDetail(version))
	default:
		out.WriteString("Decisión del cliente: pendiente\n")
	}

	out.WriteString("Comentarios:\n")
	if len(entry.Comments) == 0 {
		out.WriteString("(ninguno)\n")
	}
	for _, comment := range entry.Comments {
		fmt.Fprintf(out, "- #%d %s %s: %s", comment.ID, citation(version.Number, frameMs(comment.Frame, version.Media.FrameRate)), comment.Author, comment.Body)
		if drawing := describeDrawing(comment.Drawing); drawing != "ninguno" {
			fmt.Fprintf(out, " (dibujo: %s)", drawing)
		}
		if comment.NoChange {
			out.WriteString(" (sin cambio pedido)")
		}
		out.WriteString("\n")
	}

	out.WriteString("Transcripción:\n")
	if len(entry.Transcript) == 0 {
		out.WriteString("(sin voz)\n")
		return
	}
	for _, segment := range entry.Transcript {
		fmt.Fprintf(out, "- %s–%s %s\n", citation(version.Number, segment.StartMs), clock(segment.EndMs), segment.Text)
	}
}

func decisionDetail(version domain.Version) string {
	detail := ""
	if version.DecidedBy != "" {
		detail += " (" + version.DecidedBy
		if version.DecidedAt != nil {
			detail += ", " + version.DecidedAt.UTC().Format(dateLayout)
		}
		detail += ")"
	}
	return detail
}

func writeTasks(out *strings.Builder, tasks []domain.TaskView, numbers map[int64]int) {
	out.WriteString("\n# Tareas\n")
	if len(tasks) == 0 {
		out.WriteString("(ninguna)\n")
		return
	}
	for _, view := range tasks {
		task := view.Task
		fmt.Fprintf(out, "- %s %s — %s", citation(view.OriginNumber, task.AtMs), task.Title, label(taskStatusLabels, view.Status, string(view.Status)))
		fmt.Fprintf(out, "; generada en la ronda de la v%d", view.OriginNumber)
		if view.Carried {
			out.WriteString("; arrastrada de una ronda anterior")
		}
		if len(task.CommentIDs) > 0 {
			ids := make([]string, len(task.CommentIDs))
			for index, id := range task.CommentIDs {
				ids[index] = fmt.Sprintf("#%d", id)
			}
			fmt.Fprintf(out, "; comentarios %s", strings.Join(ids, ", "))
		}
		out.WriteString(verificationText(view.Verification, numbers))
		out.WriteString("\n")
	}
}

func verificationText(verification *domain.Verification, numbers map[int64]int) string {
	if verification == nil {
		return "; sin verificación"
	}
	number := numbers[verification.VersionID]
	var out strings.Builder
	switch verification.Status {
	case domain.VerificationStatusPending:
		fmt.Fprintf(&out, "; verificación en la v%d pendiente", number)
	case domain.VerificationStatusFailed:
		fmt.Fprintf(&out, "; verificación en la v%d fallida", number)
	default:
		fmt.Fprintf(&out, "; veredicto de la IA en la v%d: %s", number, label(verdictLabels, verification.Verdict, string(verification.Verdict)))
		if verification.Explanation != "" {
			fmt.Fprintf(&out, " (%s)", verification.Explanation)
		}
	}
	if text, ok := confirmationLabels[verification.Confirmation]; ok {
		fmt.Fprintf(&out, "; %s", text)
		if verification.ConfirmedBy != "" {
			fmt.Fprintf(&out, " (%s)", verification.ConfirmedBy)
		}
	}
	return out.String()
}
