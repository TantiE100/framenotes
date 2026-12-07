package anthropic

import (
	"context"
	"fmt"
	"strings"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"

	"framenotes/api/internal/domain"
)

const askSystem = `Respondes preguntas sobre las reuniones grabadas de una persona, usando solo el contexto que recibes: transcripciones, notas, tareas y lo que se mostró en pantalla. Todo en español, breve y directo.
- Cada dato que afirmes lleva su cita, copiada exactamente como [Reunión · mm:ss] con el nombre de la reunión tal como aparece en el contexto y el minuto de la línea que lo respalda. Pon la cita al final de la oración, antes del punto.
- Lo que solo se vio en pantalla aparece como líneas «En pantalla»; úsalo y cítalo igual.
- Si la respuesta no está en el contexto, dilo con claridad y no inventes ni completes con conocimiento general.
- No cites reuniones ni minutos que no estén en el contexto.
- Solo consultas: si te piden un cambio, explica que no puedes y dónde se hace (las tareas se marcan en Pendientes; los hablantes y el texto se corrigen dentro de la reunión).
- Si la pregunta no tiene que ver con las reuniones, declina en una oración.`

func (c *Client) Answer(ctx context.Context, input domain.AskInput, emit func(delta string) error) error {
	ctx, cancel := context.WithTimeout(ctx, askLimits.timeout)
	defer cancel()
	system, messages := askRequest(input)
	params := c.params(askLimits, system, messages)
	message, err := c.accumulate(ctx, params, emit)
	if err != nil {
		return err
	}
	return checkStop(message.StopReason, message.StopDetails)
}

func askRequest(input domain.AskInput) ([]sdk.BetaTextBlockParam, []sdk.BetaMessageParam) {
	var context strings.Builder
	for _, meeting := range input.Meetings {
		fmt.Fprintf(&context, "# Reunión: %s\nFecha: %s. Duración: %s.\n", meeting.Label, spanishDate(meeting.RecordedAt), domain.Clock(meeting.DurationMs))
		if len(meeting.Speakers) > 0 {
			fmt.Fprintf(&context, "Participantes: %s.\n", strings.Join(meeting.Speakers, ", "))
		}
		if meeting.Summary != "" {
			fmt.Fprintf(&context, "Resumen: %s\n", meeting.Summary)
		}
		for _, decision := range meeting.Decisions {
			fmt.Fprintf(&context, "Decisión: %s\n", decision)
		}
		for _, task := range meeting.Tasks {
			state := "abierta"
			if task.Done {
				state = "hecha"
			}
			owner := task.Owner
			if owner == "" {
				owner = "sin responsable"
			}
			fmt.Fprintf(&context, "Tarea (%s): %s. Responsable: %s.", state, task.Text, owner)
			if task.DueText != "" {
				fmt.Fprintf(&context, " Plazo: %s.", task.DueText)
			}
			context.WriteString("\n")
		}
		if len(meeting.Lines) > 0 {
			context.WriteString("Transcripción:\n" + renderLines(meeting.Lines))
		}
		context.WriteString("\n")
	}
	var passages strings.Builder
	for _, passage := range input.Passages {
		fmt.Fprintf(&passages, "# Pasajes relevantes de: %s\n%s\n", passage.Label, renderLines(passage.Lines))
	}

	system := []sdk.BetaTextBlockParam{{Text: askSystem}}
	if context.Len() > 0 {
		system = append(system, sdk.BetaTextBlockParam{Text: context.String(), CacheControl: sdk.NewBetaCacheControlEphemeralParam()})
	}
	messages := make([]sdk.BetaMessageParam, 0, len(input.Conversation))
	for index, message := range input.Conversation {
		if message.Role == domain.ChatRoleAssistant {
			messages = append(messages, sdk.BetaMessageParam{OfAssistant: &sdk.BetaAssistantMessageParam{Content: []sdk.BetaContentBlockParamUnion{textBlock(message.Content)}}})
			continue
		}
		var blocks []sdk.BetaContentBlockParamUnion
		if index == len(input.Conversation)-1 && passages.Len() > 0 {
			blocks = append(blocks, textBlock(passages.String()))
		}
		blocks = append(blocks, textBlock(message.Content))
		messages = append(messages, sdk.NewBetaUserMessage(blocks...))
	}
	return system, messages
}
