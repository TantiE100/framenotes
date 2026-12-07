package anthropic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

const (
	agentModel      = "claude-opus-5-5"
	auxiliaryModel  = "claude-sonnet-5-5"
	agentMaxTokens  = 32000
	maxRetries      = 2
	auxiliaryTokens = 4096
)

type Client struct {
	sdk sdk.Client
}

func NewClient(apiKey string, options ...option.RequestOption) *Client {
	base := []option.RequestOption{option.WithAPIKey(apiKey), option.WithMaxRetries(maxRetries)}
	return &Client{sdk: sdk.NewClient(append(base, options...)...)}
}

func (c *Client) Name() string {
	return agentModel
}

func toolParam(spec ports.ToolSpec) sdk.BetaToolUnionParam {
	properties, _ := spec.Schema["properties"]
	required, _ := spec.Schema["required"].([]string)
	tool := sdk.BetaToolParam{
		Name:        spec.Name,
		Description: sdk.String(spec.Description),
		InputSchema: sdk.BetaToolInputSchemaParam{Properties: properties, Required: required, ExtraFields: map[string]any{"additionalProperties": false}},
	}
	if spec.Strict {
		tool.Strict = sdk.Bool(true)
	}
	return sdk.BetaToolUnionParam{OfTool: &tool}
}

func systemBlocks(blocks []ports.SystemBlock) []sdk.BetaTextBlockParam {
	items := make([]sdk.BetaTextBlockParam, len(blocks))
	for index, block := range blocks {
		items[index] = sdk.BetaTextBlockParam{Text: block.Text}
		if block.Cache {
			items[index].CacheControl = sdk.NewBetaCacheControlEphemeralParam()
		}
	}
	return items
}

func messageParam(message ports.AgentMessage) sdk.BetaMessageParam {
	if provider, ok := message.Provider.(sdk.BetaMessageParam); ok {
		return provider
	}
	blocks := make([]sdk.BetaContentBlockParamUnion, 0, len(message.Blocks))
	for _, block := range message.Blocks {
		switch block.Kind {
		case ports.BlockToolResult:
			blocks = append(blocks, sdk.NewBetaToolResultBlock(block.ToolID, block.Text, block.IsError))
		default:
			blocks = append(blocks, sdk.NewBetaTextBlock(block.Text))
		}
	}
	if message.Role == "assistant" {
		return sdk.BetaMessageParam{OfAssistant: &sdk.BetaAssistantMessageParam{Content: blocks}}
	}
	return sdk.NewBetaUserMessage(blocks...)
}

func (c *Client) params(request ports.AgentRequest) sdk.BetaMessageNewParams {
	tools := make([]sdk.BetaToolUnionParam, len(request.Tools))
	for index, spec := range request.Tools {
		tools[index] = toolParam(spec)
	}
	messages := make([]sdk.BetaMessageParam, len(request.Messages))
	for index, message := range request.Messages {
		messages[index] = messageParam(message)
	}
	return sdk.BetaMessageNewParams{
		Model:        sdk.Model(agentModel),
		MaxTokens:    agentMaxTokens,
		Betas:        []sdk.AnthropicBeta{sdk.AnthropicBetaServerSideFallback2026_07_01},
		Fallbacks:    sdk.BetaFallbacksParamOfDefault(),
		Thinking:     sdk.BetaThinkingConfigParamUnion{OfAdaptive: &sdk.BetaThinkingConfigAdaptiveParam{}},
		OutputConfig: sdk.BetaOutputConfigParam{Effort: sdk.BetaOutputConfigEffortLow},
		System:       systemBlocks(request.System),
		Tools:        tools,
		Messages:     messages,
	}
}

func usageOf(message *sdk.BetaMessage) domain.Usage {
	return domain.Usage{
		Input: message.Usage.InputTokens, Output: message.Usage.OutputTokens,
		CacheWrite: message.Usage.CacheCreationInputTokens, CacheRead: message.Usage.CacheReadInputTokens,
	}
}

func classify(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var api *sdk.Error
	if errors.As(err, &api) {
		switch {
		case api.StatusCode == http.StatusBadRequest || api.StatusCode == http.StatusRequestEntityTooLarge:
			return fmt.Errorf("%w: %v", ports.ErrAIInvalid, err)
		case api.StatusCode >= 500 || api.StatusCode == http.StatusTooManyRequests || api.StatusCode == 529:
			return fmt.Errorf("%w: %v", ports.ErrAIUnavailable, err)
		}
	}
	return fmt.Errorf("%w: %v", ports.ErrAIUnavailable, err)
}

func (c *Client) Turn(ctx context.Context, request ports.AgentRequest, handler ports.TurnHandler) (ports.TurnResult, error) {
	stream := c.sdk.Beta.Messages.NewStreaming(ctx, c.params(request))
	defer stream.Close()
	message := &sdk.BetaMessage{}
	var results []ports.Block
	for stream.Next() {
		event := stream.Current()
		if err := message.Accumulate(event); err != nil {
			return ports.TurnResult{}, fmt.Errorf("%w: %v", ports.ErrAIInvalid, err)
		}
		switch event.Type {
		case "content_block_delta":
			if delta := event.AsContentBlockDelta().Delta; delta.Type == "text_delta" {
				if err := handler.Text(delta.Text); err != nil {
					return ports.TurnResult{}, err
				}
			}
		case "content_block_stop":
			block := message.Content[event.Index]
			if block.Type != "tool_use" {
				continue
			}
			result := handler.Tool(ctx, ports.ToolCall{ID: block.ID, Name: block.Name, Input: json.RawMessage(block.Input)})
			results = append(results, ports.Block{Kind: ports.BlockToolResult, ToolID: block.ID, Text: result.Output, IsError: result.IsError})
		}
	}
	if err := stream.Err(); err != nil {
		return ports.TurnResult{Usage: usageOf(message)}, classify(ctx, err)
	}
	turn := ports.TurnResult{Message: ports.AgentMessage{Role: "assistant", Provider: message.ToParam()}, Results: results, Usage: usageOf(message)}
	switch message.StopReason {
	case sdk.BetaStopReasonToolUse:
		turn.Stop = ports.StopToolUse
	case sdk.BetaStopReasonRefusal:
		return turn, ports.ErrAIRefused
	case sdk.BetaStopReasonMaxTokens:
		return turn, fmt.Errorf("%w: the answer was cut off", ports.ErrAIInvalid)
	default:
		turn.Stop = ports.StopEnd
	}
	return turn, nil
}

var _ ports.AgentModel = (*Client)(nil)
