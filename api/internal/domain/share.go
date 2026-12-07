package domain

import (
	"encoding/base64"
	"fmt"
	"io"
)

const ShareTokenBytes = 32

var ErrShareInvalid = notFound("Este link no está disponible.").WithCode("share_link_invalid")

func NewShareToken(random io.Reader) (string, error) {
	raw := make([]byte, ShareTokenBytes)
	if _, err := io.ReadFull(random, raw); err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}
