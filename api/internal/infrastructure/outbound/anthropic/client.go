package anthropic

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"framenotes/api/internal/domain/ports"
)

const (
	model          = "claude-opus-5-5"
	maxRetries     = 2
	imageMediaType = sdk.BetaBase64ImageSourceMediaTypeImageJPEG
)

var (
	_ ports.SceneDescriber = (*Client)(nil)
	_ ports.NoteWriter     = (*Client)(nil)
	_ ports.FollowUpFinder = (*Client)(nil)
	_ ports.Answerer       = (*Client)(nil)
)

type limits struct {
	maxTokens int64
	timeout   time.Duration
	effort    sdk.BetaOutputConfigEffort
	streaming bool
}

var (
	describeLimits = limits{maxTokens: 8000, timeout: 3 * time.Minute, effort: sdk.BetaOutputConfigEffortMedium}
	followUpLimits = limits{maxTokens: 8000, timeout: 3 * time.Minute, effort: sdk.BetaOutputConfigEffortMedium}
	notesLimits    = limits{maxTokens: 32000, timeout: 6 * time.Minute, effort: sdk.BetaOutputConfigEffortMedium, streaming: true}
	askLimits      = limits{maxTokens: 8000, timeout: 3 * time.Minute, effort: sdk.BetaOutputConfigEffortLow, streaming: true}
)

type Client struct {
	api sdk.Client
}

func NewClient(apiKey string, options ...option.RequestOption) *Client {
	all := append([]option.RequestOption{option.WithAPIKey(apiKey), option.WithMaxRetries(maxRetries)}, options...)
	return &Client{api: sdk.NewClient(all...)}
}

func (c *Client) params(setting limits, system []sdk.BetaTextBlockParam, messages []sdk.BetaMessageParam) sdk.BetaMessageNewParams {
	return sdk.BetaMessageNewParams{
		Model:        model,
		MaxTokens:    setting.maxTokens,
		Betas:        []sdk.AnthropicBeta{sdk.AnthropicBetaServerSideFallback2026_07_01},
		Fallbacks:    sdk.BetaFallbacksParamOfDefault(),
		Thinking:     sdk.BetaThinkingConfigParamUnion{OfAdaptive: &sdk.BetaThinkingConfigAdaptiveParam{}},
		OutputConfig: sdk.BetaOutputConfigParam{Effort: setting.effort},
		System:       system,
		Messages:     messages,
	}
}

func (c *Client) structured(ctx context.Context, setting limits, system string, content []sdk.BetaContentBlockParamUnion, schema map[string]any) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, setting.timeout)
	defer cancel()
	params := c.params(setting, []sdk.BetaTextBlockParam{{Text: system}}, []sdk.BetaMessageParam{sdk.NewBetaUserMessage(content...)})
	params.OutputConfig.Format = sdk.BetaJSONOutputFormatParam{Schema: schema}

	var message *sdk.BetaMessage
	if setting.streaming {
		accumulated, err := c.accumulate(ctx, params, nil)
		if err != nil {
			return "", err
		}
		message = accumulated
	} else {
		response, err := c.api.Beta.Messages.New(ctx, params)
		if err != nil {
			return "", unavailable(ctx, err)
		}
		message = response
	}
	if err := checkStop(message.StopReason, message.StopDetails); err != nil {
		return "", err
	}
	return messageText(message)
}

func (c *Client) accumulate(ctx context.Context, params sdk.BetaMessageNewParams, onText func(string) error) (*sdk.BetaMessage, error) {
	stream := c.api.Beta.Messages.NewStreaming(ctx, params)
	defer stream.Close()
	message := &sdk.BetaMessage{}
	for stream.Next() {
		event := stream.Current()
		if err := message.Accumulate(event); err != nil {
			return nil, fmt.Errorf("%w: %v", ports.ErrAIInvalid, err)
		}
		if onText == nil || event.Type != "content_block_delta" {
			continue
		}
		delta := event.AsContentBlockDelta().Delta
		if delta.Type == "text_delta" && delta.Text != "" {
			if err := onText(delta.Text); err != nil {
				return nil, err
			}
		}
	}
	if err := stream.Err(); err != nil {
		return nil, unavailable(ctx, err)
	}
	return message, nil
}

func unavailable(ctx context.Context, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	return fmt.Errorf("%w: %v", ports.ErrAIUnavailable, err)
}

func checkStop(reason sdk.BetaStopReason, details sdk.BetaRefusalStopDetails) error {
	switch reason {
	case sdk.BetaStopReasonEndTurn, sdk.BetaStopReasonStopSequence:
		return nil
	case sdk.BetaStopReasonRefusal:
		return fmt.Errorf("%w: category %q", ports.ErrAIRefused, details.Category)
	case sdk.BetaStopReasonMaxTokens:
		return fmt.Errorf("%w: output limit reached", ports.ErrAIInvalid)
	default:
		return fmt.Errorf("%w: unexpected stop reason %q", ports.ErrAIInvalid, reason)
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
		return "", fmt.Errorf("%w: no text content", ports.ErrAIInvalid)
	}
	return text.String(), nil
}

func textBlock(text string) sdk.BetaContentBlockParamUnion {
	return sdk.NewBetaTextBlock(text)
}

func imageBlock(image []byte) sdk.BetaContentBlockParamUnion {
	return sdk.NewBetaImageBlock(sdk.BetaBase64ImageSourceParam{
		Data:      base64.StdEncoding.EncodeToString(image),
		MediaType: imageMediaType,
	})
}
