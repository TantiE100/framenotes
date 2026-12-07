package anthropic_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
	"framenotes/api/internal/infrastructure/outbound/anthropic"
)

func event(name string, payload any) string {
	raw, _ := json.Marshal(payload)
	return fmt.Sprintf("event: %s\ndata: %s\n\n", name, raw)
}

type object = map[string]any

func stream(stop string, blocks ...string) string {
	var out strings.Builder
	out.WriteString(event("message_start", object{"type": "message_start", "message": object{
		"id": "msg_1", "type": "message", "role": "assistant", "model": "claude-opus-5-5", "content": []any{}, "stop_reason": nil,
		"usage": object{"input_tokens": 10, "output_tokens": 1, "cache_creation_input_tokens": 3, "cache_read_input_tokens": 4},
	}}))
	for _, block := range blocks {
		out.WriteString(block)
	}
	out.WriteString(event("message_delta", object{"type": "message_delta", "delta": object{"stop_reason": stop}, "usage": object{"output_tokens": 20}}))
	out.WriteString(event("message_stop", object{"type": "message_stop"}))
	return out.String()
}

func textBlock(index int, text string) string {
	return event("content_block_start", object{"type": "content_block_start", "index": index, "content_block": object{"type": "text", "text": ""}}) +
		event("content_block_delta", object{"type": "content_block_delta", "index": index, "delta": object{"type": "text_delta", "text": text}}) +
		event("content_block_stop", object{"type": "content_block_stop", "index": index})
}

func toolBlock(index int, name, input string) string {
	return event("content_block_start", object{"type": "content_block_start", "index": index, "content_block": object{"type": "tool_use", "id": "toolu_1", "name": name, "input": object{}}}) +
		event("content_block_delta", object{"type": "content_block_delta", "index": index, "delta": object{"type": "input_json_delta", "partial_json": input}}) +
		event("content_block_stop", object{"type": "content_block_stop", "index": index})
}

type recorder struct {
	text  strings.Builder
	calls []ports.ToolCall
	fail  error
}

func (r *recorder) Text(delta string) error {
	r.text.WriteString(delta)
	return r.fail
}

func (r *recorder) Tool(ctx context.Context, call ports.ToolCall) ports.ToolResult {
	r.calls = append(r.calls, call)
	return ports.ToolResult{Output: "hecho"}
}

func serve(t *testing.T, handler http.HandlerFunc) *anthropic.Client {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return anthropic.NewClient("test-key", option.WithBaseURL(server.URL), option.WithMaxRetries(0))
}

func sse(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte(body))
	}
}

func request() ports.AgentRequest {
	provider := ports.AgentMessage{Role: "assistant", Blocks: []ports.Block{{Kind: ports.BlockText, Text: "antes"}}}
	return ports.AgentRequest{
		System: []ports.SystemBlock{{Text: "sistema"}, {Text: "cache", Cache: true}},
		Tools: []ports.ToolSpec{
			{Name: "create_slide", Description: "crea", Schema: object{"properties": object{"x": object{"type": "string"}}, "required": []string{"x"}}, Strict: true},
			{Name: "suggest_next", Description: "sugiere", Schema: object{}},
		},
		Messages: []ports.AgentMessage{
			{Role: "user", Blocks: []ports.Block{{Kind: ports.BlockText, Text: "hola"}}},
			provider,
			{Role: "user", Blocks: []ports.Block{{Kind: ports.BlockToolResult, ToolID: "toolu_0", Text: "listo", IsError: true}}},
		},
	}
}

func TestTurnStreamsTextAndRunsTools(t *testing.T) {
	var sent object
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&sent)
		sse(stream("tool_use", textBlock(0, "Voy a crear"), toolBlock(1, "create_slide", `{"x":"1"}`)))(w, r)
	})
	handler := &recorder{}
	result, err := client.Turn(context.Background(), request(), handler)
	if err != nil || result.Stop != ports.StopToolUse || handler.text.String() != "Voy a crear" || len(handler.calls) != 1 || handler.calls[0].Name != "create_slide" || string(handler.calls[0].Input) != `{"x":"1"}` {
		t.Fatalf("%+v %v %+v", result, err, handler.calls)
	}
	if len(result.Results) != 1 || result.Results[0].Text != "hecho" || result.Message.Provider == nil {
		t.Fatalf("%+v", result)
	}
	if result.Usage.Input != 10 || result.Usage.Output != 20 || result.Usage.CacheWrite != 3 || result.Usage.CacheRead != 4 {
		t.Fatalf("%+v", result.Usage)
	}
	if sent["model"] != "claude-opus-5-5" || len(sent["tools"].([]any)) != 2 || len(sent["system"].([]any)) != 2 {
		t.Fatalf("%v", sent)
	}
	next := request()
	next.Messages[1] = result.Message
	handler = &recorder{}
	if _, err := client.Turn(context.Background(), next, handler); err != nil {
		t.Fatal(err)
	}
}

func TestTurnStopReasons(t *testing.T) {
	cases := []struct {
		stop  string
		stop2 ports.StopReason
		err   error
	}{
		{"end_turn", ports.StopEnd, nil},
		{"refusal", "", ports.ErrAIRefused},
		{"max_tokens", "", ports.ErrAIInvalid},
	}
	for _, item := range cases {
		client := serve(t, sse(stream(item.stop, textBlock(0, "hola"))))
		result, err := client.Turn(context.Background(), request(), &recorder{})
		if !errors.Is(err, item.err) || (item.err == nil && result.Stop != item.stop2) {
			t.Errorf("%s: %+v %v", item.stop, result, err)
		}
	}
}

func TestTurnFailures(t *testing.T) {
	handlerError := errors.New("el navegador se fue")
	client := serve(t, sse(stream("end_turn", textBlock(0, "hola"))))
	if _, err := client.Turn(context.Background(), request(), &recorder{fail: handlerError}); !errors.Is(err, handlerError) {
		t.Fatalf("%v", err)
	}
	statuses := map[int]error{400: ports.ErrAIInvalid, 413: ports.ErrAIInvalid, 500: ports.ErrAIUnavailable, 429: ports.ErrAIUnavailable, 529: ports.ErrAIUnavailable, 401: ports.ErrAIUnavailable}
	for status, want := range statuses {
		status := status
		failing := serve(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"no"}}`))
		})
		if _, err := failing.Turn(context.Background(), request(), &recorder{}); !errors.Is(err, want) {
			t.Errorf("%d: %v", status, err)
		}
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.Turn(cancelled, request(), &recorder{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("%v", err)
	}
	broken := serve(t, sse("event: message_start\ndata: {\"type\":\"content_block_delta\",\"index\":3,\"delta\":{\"type\":\"text_delta\",\"text\":\"x\"}}\n\n"))
	if _, err := broken.Turn(context.Background(), request(), &recorder{}); err == nil {
		t.Fatal("broken stream")
	}
	if client.Name() != "claude-opus-5-5" {
		t.Fatal("name")
	}
}

func message(blocks ...object) string {
	raw, _ := json.Marshal(object{"id": "msg", "type": "message", "role": "assistant", "model": "claude-sonnet-5-5", "content": blocks, "stop_reason": "tool_use", "usage": object{"input_tokens": 1, "output_tokens": 1}})
	return string(raw)
}

func jsonReply(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	}
}

func tool(name string, input any) object {
	return object{"type": "tool_use", "id": "toolu", "name": name, "input": input}
}

func TestSummarize(t *testing.T) {
	good := serve(t, jsonReply(message(tool("write_summary", object{"line": "Un plan comercial", "outline": []object{{"title": "Intro", "page": 2}, {"title": "Cierre", "page": 0}}}))))
	summary, err := good.Summarize(context.Background(), "plan.pdf", "texto")
	if err != nil || summary.Line != "Un plan comercial" || len(summary.Outline) != 2 || summary.Outline[0].Page == nil || summary.Outline[1].Page != nil {
		t.Fatalf("%+v %v", summary, err)
	}
	blank := serve(t, jsonReply(message(tool("write_summary", object{"line": " ", "outline": []object{}}))))
	if _, err := blank.Summarize(context.Background(), "x", "y"); !errors.Is(err, ports.ErrAIInvalid) {
		t.Fatalf("%v", err)
	}
	missing := serve(t, jsonReply(message(object{"type": "text", "text": "hola"})))
	if _, err := missing.Summarize(context.Background(), "x", "y"); !errors.Is(err, ports.ErrAIInvalid) {
		t.Fatalf("%v", err)
	}
	notJSON := serve(t, jsonReply(message(tool("write_summary", "texto"))))
	if _, err := notJSON.Summarize(context.Background(), "x", "y"); !errors.Is(err, ports.ErrAIInvalid) {
		t.Fatalf("%v", err)
	}
	failing := serve(t, func(w http.ResponseWriter, r *http.Request) { http.Error(w, "x", 500) })
	if _, err := failing.Summarize(context.Background(), "x", "y"); !errors.Is(err, ports.ErrAIUnavailable) {
		t.Fatalf("%v", err)
	}
}

func TestFindings(t *testing.T) {
	query := object{"dataset_id": 3, "filters": []object{{"column": "region", "op": "eq", "values": []string{"Norte"}}}, "group_by": []object{{"column": "region", "bucket": ""}}, "measures": []object{{"column": "total", "aggregate": "sum"}}, "order_by": []object{{"output": 1, "direction": "desc"}}, "limit": 5}
	empty := object{"dataset_id": 0, "filters": []object{}, "group_by": []object{}, "measures": []object{}, "order_by": []object{}, "limit": 0}
	answer := object{"findings": []object{
		{"text": "Total {{f1}}", "op": "value", "operands": []object{query}, "format": object{"style": "currency", "decimals": 1, "scale": "million", "unit": "Bs"}, "layout": "chart", "chart_query": query},
		{"text": "Otro {{f1}}", "op": "value", "operands": []object{query}, "format": object{"style": "number", "decimals": 0, "scale": "one", "unit": ""}, "layout": "stat", "chart_query": empty},
	}}
	client := serve(t, jsonReply(message(tool("propose_findings", answer))))
	profiles := []ports.ColumnProfile{{Column: domain.Column{Key: "total", Label: "Total", Type: domain.ColumnNumber}, Summary: "de 1 a 9"}}
	proposals, err := client.Findings(context.Background(), domain.Dataset{ID: 3, FileName: "ventas.csv", RowCount: 10}, profiles)
	if err != nil || len(proposals) != 2 || proposals[0].Query == nil || *proposals[0].Query.Limit != 5 || proposals[0].Format.Unit == nil || proposals[1].Query != nil || proposals[1].Format.Unit != nil {
		t.Fatalf("%+v %v", proposals, err)
	}
	notJSON := serve(t, jsonReply(message(tool("propose_findings", "x"))))
	if _, err := notJSON.Findings(context.Background(), domain.Dataset{}, nil); !errors.Is(err, ports.ErrAIInvalid) {
		t.Fatalf("%v", err)
	}
	failing := serve(t, func(w http.ResponseWriter, r *http.Request) { http.Error(w, "x", 500) })
	if _, err := failing.Findings(context.Background(), domain.Dataset{}, nil); err == nil {
		t.Fatal("failing")
	}
}
