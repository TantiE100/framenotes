package anthropic

import (
	"context"
	"fmt"
	"strings"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"

	"framenotes/api/internal/domain"
)

const followUpSystem = `Recibes la transcripción de una reunión y una lista de tareas abiertas de reuniones anteriores. Para cada tarea que en esta reunión se mencione de forma inequívoca, devuelve un seguimiento:
- task_id: el de la tarea.
- segment_id: el fragmento [sN] donde se habla de ella.
- status: progressed si hay avance, done si se dice que ya está lista, blocked si se dice que está trabada o postergada.
- quote: una cita textual, copiada tal cual, del fragmento indicado.
Máximo un seguimiento por tarea. Si una tarea no se menciona, no la incluyas; si ninguna se menciona, devuelve la lista vacía. No inventes.`

var followUpSchema = object([]string{"follow_ups"}, map[string]any{"follow_ups": array(object([]string{"task_id", "segment_id", "status", "quote"}, map[string]any{
	"task_id": integer, "segment_id": integer, "status": enum("progressed", "done", "blocked"), "quote": text,
}))})

type followUpAnswer struct {
	FollowUps []struct {
		TaskID    int64  `json:"task_id"`
		SegmentID int64  `json:"segment_id"`
		Status    string `json:"status"`
		Quote     string `json:"quote"`
	} `json:"follow_ups"`
}

func (c *Client) Find(ctx context.Context, input domain.FollowUpInput) ([]domain.FollowUpDraft, error) {
	var prompt strings.Builder
	prompt.WriteString("# Tareas abiertas\n")
	for _, task := range input.Tasks {
		owner := task.Owner
		if owner == "" {
			owner = "sin responsable"
		}
		fmt.Fprintf(&prompt, "[t%d] %s (responsable: %s; de «%s», %s)\n", task.ID, task.Text, owner, task.MeetingTitle, spanishDate(task.RecordedAt))
	}
	prompt.WriteString("\n" + renderDigest(input.Digest))
	raw, err := c.structured(ctx, followUpLimits, followUpSystem, []sdk.BetaContentBlockParamUnion{textBlock(prompt.String())}, followUpSchema)
	if err != nil {
		return nil, err
	}
	var answer followUpAnswer
	if err := decode(raw, &answer); err != nil {
		return nil, err
	}
	drafts := make([]domain.FollowUpDraft, 0, len(answer.FollowUps))
	for _, followUp := range answer.FollowUps {
		drafts = append(drafts, domain.FollowUpDraft{TaskID: followUp.TaskID, SegmentID: followUp.SegmentID, Status: domain.FollowUpStatus(followUp.Status), Quote: followUp.Quote})
	}
	return drafts, nil
}
