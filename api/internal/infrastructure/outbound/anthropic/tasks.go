package anthropic

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"

	"framenotes/api/internal/domain"
)

const tasksSystem = `Eres el asistente de un editor de video que convierte los comentarios de un cliente en tareas de edición.

Recibes los comentarios de una ronda de revisión. Cada comentario trae su id, el momento del video (mm:ss), su autor, su texto, la descripción de su dibujo y el cuadro del video en ese momento. Los dibujos usan coordenadas relativas al cuadro: x de 0 (izquierda) a 1 (derecha) e y de 0 (arriba) a 1 (abajo). Usa el cuadro y el dibujo para entender a qué se refiere el comentario.

Reglas:
- Cada tarea es un cambio concreto y accionable para el editor. El título está en español, empieza con un verbo en infinitivo (por ejemplo «Cambiar», «Acortar», «Subir») y dice qué hacer y dónde, sin rodeos y en una sola oración.
- Si varios comentarios piden lo mismo, agrúpalos en una sola tarea que liste todos sus ids, empezando por el del momento más temprano.
- Si un comentario pide varias cosas distintas, crea una tarea por cada cosa y repite el id de ese comentario en cada una.
- Si un comentario no pide ningún cambio (un elogio, una observación, una pregunta ya resuelta), no crees tarea y pon su id en no_change.
- Usa únicamente los ids que recibes. Cada comentario debe aparecer en al menos una tarea o en no_change, nunca en ambos.
- No inventes cambios que el cliente no pidió.`

var tasksSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"tasks": map[string]any{
			"type": "array",
			"items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"title":       map[string]any{"type": "string"},
					"comment_ids": map[string]any{"type": "array", "items": map[string]any{"type": "integer"}},
				},
				"required":             []string{"title", "comment_ids"},
				"additionalProperties": false,
			},
		},
		"no_change": map[string]any{"type": "array", "items": map[string]any{"type": "integer"}},
	},
	"required":             []string{"tasks", "no_change"},
	"additionalProperties": false,
}

type proposalPayload struct {
	Tasks    *[]taskPayload `json:"tasks"`
	NoChange *[]int64       `json:"no_change"`
}

type taskPayload struct {
	Title      *string  `json:"title"`
	CommentIDs *[]int64 `json:"comment_ids"`
}

func (c *Client) Propose(ctx context.Context, input domain.TaskInput) (domain.TaskProposal, error) {
	if len(input.Comments) == 0 {
		return domain.TaskProposal{}, fmt.Errorf("%w: no comments", ErrInvalidInput)
	}
	text, err := c.structured(ctx, tasksSystem, tasksContent(input), tasksSchema)
	if err != nil {
		return domain.TaskProposal{}, fmt.Errorf("propose tasks: %w", err)
	}
	proposal, err := parseProposal(text)
	if err != nil {
		return domain.TaskProposal{}, fmt.Errorf("propose tasks: %w", err)
	}
	return proposal, nil
}

func tasksContent(input domain.TaskInput) []sdk.BetaContentBlockParamUnion {
	header := fmt.Sprintf("Proyecto: %s\nCliente: %s\nVersión revisada: v%d\nComentarios de la ronda: %d",
		input.Project.Name, input.Project.Client, input.VersionNumber, len(input.Comments))
	blocks := []sdk.BetaContentBlockParamUnion{textBlock(header)}
	for _, item := range input.Comments {
		description := fmt.Sprintf("Comentario %d\nMomento: %s\nAutor: %s\nTexto: %s\nDibujo: %s",
			item.Comment.ID, clock(item.AtMs), item.Comment.Author, item.Comment.Body, describeDrawing(item.Comment.Drawing))
		if len(item.Image) == 0 {
			blocks = append(blocks, textBlock(description+"\nCuadro: no disponible"))
			continue
		}
		blocks = append(blocks, textBlock(description+"\nCuadro del video en ese momento:"), imageBlock(item.Image))
	}
	return blocks
}

func parseProposal(text string) (domain.TaskProposal, error) {
	var payload proposalPayload
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&payload); err != nil {
		return domain.TaskProposal{}, fmt.Errorf("%w: %v", ErrInvalidResponse, err)
	}
	if payload.Tasks == nil || payload.NoChange == nil {
		return domain.TaskProposal{}, fmt.Errorf("%w: missing tasks or no_change", ErrInvalidResponse)
	}
	proposal := domain.TaskProposal{
		Tasks:    make([]domain.ProposedTask, 0, len(*payload.Tasks)),
		NoChange: *payload.NoChange,
	}
	for index, task := range *payload.Tasks {
		if task.Title == nil || task.CommentIDs == nil {
			return domain.TaskProposal{}, fmt.Errorf("%w: task %d is missing title or comment_ids", ErrInvalidResponse, index)
		}
		proposal.Tasks = append(proposal.Tasks, domain.ProposedTask{Title: *task.Title, CommentIDs: *task.CommentIDs})
	}
	return proposal, nil
}
