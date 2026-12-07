package anthropic

import (
	"context"
	"fmt"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"

	"framenotes/api/internal/domain"
)

const describeSystem = `Describes cuadros de la grabación de una reunión para que luego se pueda buscar y preguntar por lo que se mostró. Para cada cuadro: description, en español, una o dos oraciones sobre qué se ve (tipo de pantalla, tema, datos clave como cifras); visible_text, todo el texto legible del cuadro tal como aparece, una línea por renglón, o vacío si no hay. No inventes texto que no se lea. Responde un elemento por cada scene_id recibido.`

var describeSchema = object([]string{"scenes"}, map[string]any{"scenes": array(object([]string{"scene_id", "description", "visible_text"}, map[string]any{
	"scene_id": integer, "description": text, "visible_text": text,
}))})

type describeAnswer struct {
	Scenes []struct {
		SceneID     int64  `json:"scene_id"`
		Description string `json:"description"`
		VisibleText string `json:"visible_text"`
	} `json:"scenes"`
}

func (c *Client) Describe(ctx context.Context, batch domain.SceneBatch) ([]domain.SceneDescription, error) {
	content := []sdk.BetaContentBlockParamUnion{textBlock("Reunión: " + batch.MeetingTitle + ".")}
	requested := make([]int64, 0, len(batch.Scenes))
	for _, scene := range batch.Scenes {
		requested = append(requested, scene.ID)
		header := fmt.Sprintf("Escena %d, en %s.", scene.ID, domain.Clock(scene.AtMs))
		if len(scene.Speech) > 0 {
			header += " Lo que se dice cerca:\n"
			for _, segment := range scene.Speech {
				header += fmt.Sprintf("[%s] %s\n", domain.Clock(segment.AtMs), segment.Text)
			}
		}
		content = append(content, textBlock(header), imageBlock(scene.Image))
	}
	raw, err := c.structured(ctx, describeLimits, describeSystem, content, describeSchema)
	if err != nil {
		return nil, err
	}
	var answer describeAnswer
	if err := decode(raw, &answer); err != nil {
		return nil, err
	}
	got := make([]domain.SceneDescription, 0, len(answer.Scenes))
	for _, scene := range answer.Scenes {
		got = append(got, domain.SceneDescription{SceneID: scene.SceneID, Description: scene.Description, VisibleText: scene.VisibleText})
	}
	return domain.ValidateDescriptions(requested, got)
}
