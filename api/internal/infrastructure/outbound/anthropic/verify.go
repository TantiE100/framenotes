package anthropic

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"

	"framenotes/api/internal/domain"
)

const verifySystem = `Eres el verificador de un editor de video. Una tarea de edición salió de los comentarios de un cliente sobre una versión del video. Te muestran el cuadro de la versión anterior y el de la versión nueva en el mismo momento del video, además de la transcripción de ambas versiones alrededor de ese momento. Decide si la tarea quedó resuelta.

Veredictos:
- resolved: lo pedido se ve cumplido en el cuadro nuevo, o se escucha cumplido en la transcripción nueva.
- unresolved: la evidencia visible o la transcripción muestran que lo pedido sigue igual o quedó peor.
- unconfirmed: no hay evidencia suficiente.

Regla obligatoria: si lo pedido no se puede ver en el cuadro ni escuchar en la transcripción (música, efectos de sonido, volumen, ritmo, un plano que cambió por un recorte o por un cambio de duración), el veredicto es unconfirmed. Solo usa resolved cuando la evidencia sea visible en el cuadro o esté en la transcripción. Ante la duda, unconfirmed.

La explicación son una o dos oraciones en español, claras para el cliente, que mencionan la evidencia que viste o por qué no se puede confirmar. No inventes lo que no aparece en los datos.`

var verifySchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"verdict":     map[string]any{"type": "string", "enum": []string{"resolved", "unresolved", "unconfirmed"}},
		"explanation": map[string]any{"type": "string"},
	},
	"required":             []string{"verdict", "explanation"},
	"additionalProperties": false,
}

type verdictPayload struct {
	Verdict     *string `json:"verdict"`
	Explanation *string `json:"explanation"`
}

func (c *Client) Verify(ctx context.Context, input domain.VerificationInput) (domain.VerificationResult, error) {
	if len(input.BeforeImage) == 0 || len(input.AfterImage) == 0 {
		return domain.VerificationResult{}, fmt.Errorf("%w: both frames are required", ErrInvalidInput)
	}
	text, err := c.structured(ctx, verifySystem, verifyContent(input), verifySchema)
	if err != nil {
		return domain.VerificationResult{}, fmt.Errorf("verify task: %w", err)
	}
	result, err := parseVerdict(text)
	if err != nil {
		return domain.VerificationResult{}, fmt.Errorf("verify task: %w", err)
	}
	return result, nil
}

func verifyContent(input domain.VerificationInput) []sdk.BetaContentBlockParamUnion {
	var task strings.Builder
	fmt.Fprintf(&task, "Tarea: %s\nMomento: %s\nComentarios de origen:", input.Task.Title, clock(input.Task.AtMs))
	for _, comment := range input.Comments {
		fmt.Fprintf(&task, "\n- Comentario %d, de %s: %s\n  Dibujo: %s", comment.ID, comment.Author, comment.Body, describeDrawing(comment.Drawing))
	}
	return []sdk.BetaContentBlockParamUnion{
		textBlock(task.String()),
		textBlock(fmt.Sprintf("Versión %d (antes), cuadro en %s:", input.BeforeNumber, clock(input.Task.AtMs))),
		imageBlock(input.BeforeImage),
		textBlock(fmt.Sprintf("Versión %d (después), cuadro en %s:", input.AfterNumber, clock(input.Task.AtMs))),
		imageBlock(input.AfterImage),
		textBlock(fmt.Sprintf("Transcripción de la versión %d (antes) alrededor de ese momento:\n%s",
			input.BeforeNumber, describeSpeech(input.BeforeSpeech))),
		textBlock(fmt.Sprintf("Transcripción de la versión %d (después) alrededor de ese momento:\n%s",
			input.AfterNumber, describeSpeech(input.AfterSpeech))),
	}
}

func parseVerdict(text string) (domain.VerificationResult, error) {
	var payload verdictPayload
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&payload); err != nil {
		return domain.VerificationResult{}, fmt.Errorf("%w: %v", ErrInvalidResponse, err)
	}
	if payload.Verdict == nil || payload.Explanation == nil {
		return domain.VerificationResult{}, fmt.Errorf("%w: missing verdict or explanation", ErrInvalidResponse)
	}
	verdict := domain.Verdict(*payload.Verdict)
	switch verdict {
	case domain.VerdictResolved, domain.VerdictUnresolved, domain.VerdictUnconfirmed:
	default:
		return domain.VerificationResult{}, fmt.Errorf("%w: unknown verdict %q", ErrInvalidResponse, *payload.Verdict)
	}
	if strings.TrimSpace(*payload.Explanation) == "" {
		return domain.VerificationResult{}, fmt.Errorf("%w: empty explanation", ErrInvalidResponse)
	}
	return domain.VerificationResult{Verdict: verdict, Explanation: strings.TrimSpace(*payload.Explanation)}, nil
}
