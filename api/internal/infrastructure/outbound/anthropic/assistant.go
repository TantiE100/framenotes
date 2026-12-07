package anthropic

import (
	"context"
	"fmt"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"

	"framenotes/api/internal/domain"
)

const assistantSystem = `Eres el asistente de Framenotes, una aplicación donde un editor de video sube versiones de un video y un cliente las revisa con comentarios, pide cambios o aprueba. Te doy los datos de un solo proyecto y respondes preguntas sobre él.

Reglas:
- Responde siempre en español, breve y directo, con datos del proyecto.
- Cada vez que menciones un momento de un video, cítalo exactamente con el formato [v2 · 01:23]: la letra v, el número de versión, un espacio, el punto medio ·, un espacio y el tiempo mm:ss, todo entre corchetes. Usa ese formato aunque el dato venga en otra forma, y no escribas momentos sin su versión.
- Si la respuesta no está en los datos del proyecto, di que no tienes esa información. No inventes versiones, comentarios, tareas, momentos ni frases de la transcripción.
- Solo consultas: nunca cambias nada. Si te piden borrar o editar un comentario, aprobar, pedir cambios, subir una versión, cerrar o reabrir una tarea o cualquier otra acción, explica que solo puedes consultar y di dónde se hace en la aplicación: los comentarios, la decisión de aprobar o pedir cambios y la confirmación de tareas los hace el cliente desde su enlace de revisión; subir versiones y reintentar la generación de tareas lo hace el editor desde el proyecto.
- Si la pregunta no tiene que ver con este proyecto, declina en una sola oración y ofrece volver al proyecto.
- Las tareas, veredictos y confirmaciones son los de los datos; distingue lo que dijo la IA de lo que confirmó el cliente.`

func (c *Client) Answer(ctx context.Context, digest domain.ProjectDigest, conversation []domain.ChatMessage, emit func(delta string) error) error {
	messages, err := chatMessages(conversation)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, assistantTimeout)
	defer cancel()

	params := sdk.BetaMessageNewParams{
		Model:        model,
		MaxTokens:    assistantMaxTokens,
		Betas:        []sdk.AnthropicBeta{sdk.AnthropicBetaServerSideFallback2026_07_01},
		Fallbacks:    sdk.BetaFallbacksParamOfDefault(),
		Thinking:     sdk.BetaThinkingConfigParamUnion{OfAdaptive: &sdk.BetaThinkingConfigAdaptiveParam{}},
		OutputConfig: sdk.BetaOutputConfigParam{Effort: assistantEffort},
		System: []sdk.BetaTextBlockParam{
			{Text: assistantSystem},
			{Text: digestText(digest), CacheControl: sdk.NewBetaCacheControlEphemeralParam()},
		},
		Messages: messages,
	}

	stream := c.api.Beta.Messages.NewStreaming(ctx, params)
	defer func() { _ = stream.Close() }()

	var message sdk.BetaMessage
	for stream.Next() {
		event := stream.Current()
		if err := message.Accumulate(event); err != nil {
			return fmt.Errorf("answer: %w: %v", ErrInvalidResponse, err)
		}
		delta, ok := textDelta(event)
		if !ok || delta == "" {
			continue
		}
		if err := emit(delta); err != nil {
			return fmt.Errorf("answer: emit: %w", err)
		}
	}
	if err := stream.Err(); err != nil {
		return fmt.Errorf("answer: claude stream: %w", err)
	}
	if err := checkStop(message.StopReason, message.StopDetails); err != nil {
		return fmt.Errorf("answer: %w", err)
	}
	return nil
}

func textDelta(event sdk.BetaRawMessageStreamEventUnion) (string, bool) {
	blockDelta, ok := event.AsAny().(sdk.BetaRawContentBlockDeltaEvent)
	if !ok {
		return "", false
	}
	text, ok := blockDelta.Delta.AsAny().(sdk.BetaTextDelta)
	if !ok {
		return "", false
	}
	return text.Text, true
}

func chatMessages(conversation []domain.ChatMessage) ([]sdk.BetaMessageParam, error) {
	if len(conversation) == 0 {
		return nil, fmt.Errorf("%w: empty conversation", ErrInvalidInput)
	}
	messages := make([]sdk.BetaMessageParam, 0, len(conversation))
	for index, message := range conversation {
		switch message.Role {
		case domain.ChatRoleUser:
			messages = append(messages, sdk.NewBetaUserMessage(textBlock(message.Content)))
		case domain.ChatRoleAssistant:
			messages = append(messages, sdk.BetaMessageParam{OfAssistant: &sdk.BetaAssistantMessageParam{
				Content: []sdk.BetaContentBlockParamUnion{textBlock(message.Content)},
			}})
		default:
			return nil, fmt.Errorf("%w: message %d has role %q", ErrInvalidInput, index, message.Role)
		}
	}
	if conversation[len(conversation)-1].Role != domain.ChatRoleUser {
		return nil, fmt.Errorf("%w: the last message must come from the user", ErrInvalidInput)
	}
	return messages, nil
}
