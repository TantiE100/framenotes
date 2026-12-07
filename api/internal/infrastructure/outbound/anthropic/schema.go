package anthropic

import (
	"encoding/json"
	"fmt"

	"framenotes/api/internal/domain/ports"
)

func nullable(kind string) map[string]any {
	return map[string]any{"anyOf": []any{map[string]any{"type": kind}, map[string]any{"type": "null"}}}
}

func object(required []string, properties map[string]any) map[string]any {
	return map[string]any{"type": "object", "additionalProperties": false, "required": required, "properties": properties}
}

func array(items map[string]any) map[string]any {
	return map[string]any{"type": "array", "items": items}
}

func enum(values ...string) map[string]any {
	options := make([]any, len(values))
	for index, value := range values {
		options[index] = value
	}
	return map[string]any{"type": "string", "enum": options}
}

var (
	text    = map[string]any{"type": "string"}
	integer = map[string]any{"type": "integer"}
)

func decode(content string, target any) error {
	if err := json.Unmarshal([]byte(content), target); err != nil {
		return fmt.Errorf("%w: %v", ports.ErrAIInvalid, err)
	}
	return nil
}
