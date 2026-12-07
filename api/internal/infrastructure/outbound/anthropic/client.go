package anthropic

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"framenotes/api/internal/domain/ports"
)

const (
	model               = "claude-opus-5-5"
	structuredEffort    = sdk.BetaOutputConfigEffortMedium
	assistantEffort     = sdk.BetaOutputConfigEffortLow
	structuredMaxTokens = 16000
	assistantMaxTokens  = 8000
	structuredTimeout   = 4 * time.Minute
	assistantTimeout    = 3 * time.Minute
	maxRetries          = 2
	imageMediaType      = sdk.BetaBase64ImageSourceMediaTypeImageJPEG
)

var (
	ErrRefused         = errors.New("claude refused the request")
	ErrTruncated       = errors.New("claude reached the output limit")
	ErrInvalidResponse = errors.New("claude returned an invalid response")
	ErrInvalidInput    = errors.New("invalid input for claude")
)

var (
	_ ports.TaskWriter     = (*Client)(nil)
	_ ports.ChangeVerifier = (*Client)(nil)
	_ ports.Assistant      = (*Client)(nil)
)

type Client struct {
	api sdk.Client
}

func NewClient(apiKey string, options ...option.RequestOption) *Client {
	all := append([]option.RequestOption{option.WithAPIKey(apiKey), option.WithMaxRetries(maxRetries)}, options...)
	return &Client{api: sdk.NewClient(all...)}
}

func (c *Client) structured(ctx context.Context, system string, content []sdk.BetaContentBlockParamUnion, schema map[string]any) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, structuredTimeout)
	defer cancel()

	params := sdk.BetaMessageNewParams{
		Model:     model,
		MaxTokens: structuredMaxTokens,
		Betas:     []sdk.AnthropicBeta{sdk.AnthropicBetaServerSideFallback2026_07_01},
		Fallbacks: sdk.BetaFallbacksParamOfDefault(),
		Thinking:  sdk.BetaThinkingConfigParamUnion{OfAdaptive: &sdk.BetaThinkingConfigAdaptiveParam{}},
		OutputConfig: sdk.BetaOutputConfigParam{
			Effort: structuredEffort,
			Format: sdk.BetaJSONOutputFormatParam{Schema: schema},
		},
		System:   []sdk.BetaTextBlockParam{{Text: system}},
		Messages: []sdk.BetaMessageParam{sdk.NewBetaUserMessage(content...)},
	}
	message, err := c.api.Beta.Messages.New(ctx, params)
	if err != nil {
		return "", fmt.Errorf("claude request: %w", err)
	}
	if err := checkStop(message.StopReason, message.StopDetails); err != nil {
		return "", err
	}
	return messageText(message)
}

func checkStop(reason sdk.BetaStopReason, details sdk.BetaRefusalStopDetails) error {
	switch reason {
	case sdk.BetaStopReasonEndTurn, sdk.BetaStopReasonStopSequence:
		return nil
	case sdk.BetaStopReasonRefusal:
		if details.Category != "" {
			return fmt.Errorf("%w: category %s", ErrRefused, details.Category)
		}
		return ErrRefused
	case sdk.BetaStopReasonMaxTokens:
		return ErrTruncated
	default:
		return fmt.Errorf("%w: unexpected stop reason %q", ErrInvalidResponse, reason)
	}
}

func messageText(message *sdk.BetaMessage) (string, error) {
	var text strings.Builder
	for _, block := range message.Content {
		if part, ok := block.AsAny().(sdk.BetaTextBlock); ok {
			text.WriteString(part.Text)
		}
	}
	if strings.TrimSpace(text.String()) == "" {
		return "", fmt.Errorf("%w: no text content", ErrInvalidResponse)
	}
	return text.String(), nil
}

func textBlock(text string) sdk.BetaContentBlockParamUnion {
	return sdk.NewBetaTextBlock(text)
}

func imageBlock(image []byte) sdk.BetaContentBlockParamUnion {
	return sdk.NewBetaImageBlock(sdk.BetaBase64ImageSourceParam{
		Data:      encodeBase64(image),
		MediaType: imageMediaType,
	})
}
