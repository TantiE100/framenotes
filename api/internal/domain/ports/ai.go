package ports

import (
	"context"
	"encoding/json"
	"errors"

	"framenotes/api/internal/domain"
)

var (
	ErrAIRefused     = errors.New("the AI refused the request")
	ErrAIInvalid     = errors.New("the AI answer does not meet its schema")
	ErrAIUnavailable = errors.New("the AI did not answer")
)

type ToolSpec struct {
	Name        string
	Description string
	Schema      map[string]any
	Strict      bool
}

type SystemBlock struct {
	Text  string
	Cache bool
}

type BlockKind string

const (
	BlockText       BlockKind = "text"
	BlockToolUse    BlockKind = "tool_use"
	BlockToolResult BlockKind = "tool_result"
)

type Block struct {
	Kind     BlockKind
	Text     string
	ToolID   string
	ToolName string
	Input    json.RawMessage
	IsError  bool
}

type AgentMessage struct {
	Role     string
	Blocks   []Block
	Provider any
}

type AgentRequest struct {
	System   []SystemBlock
	Tools    []ToolSpec
	Messages []AgentMessage
}

type ToolCall struct {
	ID    string
	Name  string
	Input json.RawMessage
}

type ToolResult struct {
	Output  string
	IsError bool
}

type TurnHandler interface {
	Text(delta string) error
	Tool(ctx context.Context, call ToolCall) ToolResult
}

type StopReason string

const (
	StopEnd     StopReason = "end_turn"
	StopToolUse StopReason = "tool_use"
)

type TurnResult struct {
	Message AgentMessage
	Results []Block
	Stop    StopReason
	Usage   domain.Usage
}

type AgentModel interface {
	Turn(ctx context.Context, request AgentRequest, handler TurnHandler) (TurnResult, error)
	Name() string
}

type SourceSummary struct {
	Line    string
	Outline []domain.OutlineEntry
}

type Summarizer interface {
	Summarize(ctx context.Context, name, text string) (SourceSummary, error)
}

type ProposedFinding struct {
	Text    string
	Formula domain.Formula
	Format  domain.FigureFormat
	Layout  domain.FindingLayout
	Query   *domain.DataQuery
}

type Analyst interface {
	Findings(ctx context.Context, dataset domain.Dataset, profiles []ColumnProfile) ([]ProposedFinding, error)
}
