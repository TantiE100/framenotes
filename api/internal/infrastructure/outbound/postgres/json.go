package postgres

import (
	"encoding/json"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/infrastructure/wire"
)

func encode(value any) []byte {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(fmt.Sprintf("encode json: %v", err))
	}
	return raw
}

func decodeContent(raw []byte) (domain.Content, error) {
	var content wire.Content
	if err := json.Unmarshal(raw, &content); err != nil {
		return domain.Content{}, fmt.Errorf("decode slide content: %w", err)
	}
	return content.ToDomain(), nil
}

func decodeTheme(raw []byte) (domain.Theme, error) {
	var theme wire.Theme
	if err := json.Unmarshal(raw, &theme); err != nil {
		return domain.Theme{}, fmt.Errorf("decode theme: %w", err)
	}
	return theme.ToDomain(), nil
}

func encodeTheme(theme domain.Theme) []byte {
	return encode(wire.ThemeFrom(theme))
}

func encodeContent(content domain.Content) []byte {
	return encode(wire.ContentFrom(content))
}

func decodeInts(raw []byte) []int64 {
	var values []int64
	_ = json.Unmarshal(raw, &values)
	return values
}

func decodeStrings(raw []byte) []string {
	var values []string
	_ = json.Unmarshal(raw, &values)
	return values
}
