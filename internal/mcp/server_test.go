package mcp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
	"github.com/cwchiu/fhl-bible-go/internal/mcp"
)

// fakeVerseFetcher returns a fixed QBResponse for any query.
type fakeVerseFetcher struct{}

func (f *fakeVerseFetcher) Fetch(_ context.Context, _ fhl.QBQuery) (fhl.QBResponse, error) {
	return fhl.QBResponse{
		Status:      "success",
		RecordCount: 1,
		Version:     "nstrunv",
		Records: []fhl.Verse{{
			Book:      1,
			English:   "Gen",
			Chinese:   "創",
			Chapter:   1,
			Verse:     1,
			BibleText: "起初，神創造天地。",
		}},
	}, nil
}

func newTestServer(deps mcp.Dependencies) *mcp.Server {
	logger := slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil))
	return mcp.NewServer(deps, logger)
}

// runMessages sends one or more newline-delimited JSON messages, returns the responses.
func runMessages(t *testing.T, server *mcp.Server, messages ...string) []map[string]any {
	t.Helper()
	input := strings.Join(messages, "\n") + "\n"
	var out bytes.Buffer
	err := server.Serve(context.Background(), strings.NewReader(input), &out)
	if err != nil {
		t.Fatalf("Serve returned error: %v", err)
	}

	var responses []map[string]any
	dec := json.NewDecoder(&out)
	for dec.More() {
		var m map[string]any
		if err := dec.Decode(&m); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		responses = append(responses, m)
	}
	return responses
}

func TestServe_Initialize(t *testing.T) {
	server := newTestServer(mcp.Dependencies{})
	msg := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`
	responses := runMessages(t, server, msg)

	if len(responses) != 1 {
		t.Fatalf("want 1 response, got %d", len(responses))
	}
	result, ok := responses[0]["result"].(map[string]any)
	if !ok {
		t.Fatalf("expected result object, got: %v", responses[0])
	}
	if v, _ := result["protocolVersion"].(string); v != "2024-11-05" {
		t.Errorf("protocolVersion = %q, want 2024-11-05", v)
	}
	if _, ok := result["capabilities"]; !ok {
		t.Error("missing capabilities in initialize response")
	}
}

func TestServe_Ping(t *testing.T) {
	server := newTestServer(mcp.Dependencies{})
	msg := `{"jsonrpc":"2.0","id":2,"method":"ping"}`
	responses := runMessages(t, server, msg)
	if len(responses) != 1 {
		t.Fatalf("want 1 response, got %d", len(responses))
	}
	if responses[0]["error"] != nil {
		t.Errorf("unexpected error: %v", responses[0]["error"])
	}
}

func TestServe_ToolsList(t *testing.T) {
	server := newTestServer(mcp.Dependencies{})
	msg := `{"jsonrpc":"2.0","id":3,"method":"tools/list"}`
	responses := runMessages(t, server, msg)
	if len(responses) != 1 {
		t.Fatalf("want 1 response, got %d", len(responses))
	}
	result, ok := responses[0]["result"].(map[string]any)
	if !ok {
		t.Fatalf("expected result object")
	}
	tools, ok := result["tools"].([]any)
	if !ok {
		t.Fatalf("expected tools array")
	}
	if len(tools) != 4 {
		t.Errorf("want 4 tools, got %d", len(tools))
	}
	names := make([]string, len(tools))
	for i, tt := range tools {
		m := tt.(map[string]any)
		names[i] = m["name"].(string)
	}
	want := []string{"verse", "books", "commentary", "words"}
	for _, w := range want {
		found := false
		for _, n := range names {
			if n == w {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("tool %q not found in list %v", w, names)
		}
	}
}

func TestServe_ToolsCall_Verse(t *testing.T) {
	deps := mcp.Dependencies{
		Fetcher: &fakeVerseFetcher{},
		Timeout: 5 * time.Second,
	}
	server := newTestServer(deps)
	msg := `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"verse","arguments":{"book":1,"chapter":1,"verse":"1"}}}`
	responses := runMessages(t, server, msg)
	if len(responses) != 1 {
		t.Fatalf("want 1 response, got %d", len(responses))
	}
	result, ok := responses[0]["result"].(map[string]any)
	if !ok {
		t.Fatalf("expected result, got error: %v", responses[0]["error"])
	}
	if result["isError"] == true {
		t.Errorf("unexpected isError=true in result %v", result)
	}
	content, _ := result["content"].([]any)
	if len(content) == 0 {
		t.Error("expected non-empty content")
	}
	first := content[0].(map[string]any)
	if first["type"] != "text" {
		t.Errorf("type = %q, want text", first["type"])
	}
	text, _ := first["text"].(string)
	if !strings.Contains(text, "創") {
		t.Errorf("text does not contain expected Chinese: %q", text)
	}
}

func TestServe_ToolsCall_Books(t *testing.T) {
	server := newTestServer(mcp.Dependencies{Timeout: 5 * time.Second})
	msg := `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"books","arguments":{}}}`
	responses := runMessages(t, server, msg)
	if len(responses) != 1 {
		t.Fatalf("want 1 response, got %d", len(responses))
	}
	result, ok := responses[0]["result"].(map[string]any)
	if !ok {
		t.Fatalf("expected result: %v", responses[0])
	}
	if result["isError"] == true {
		t.Errorf("unexpected isError=true")
	}
	content := result["content"].([]any)
	text := content[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, "Gen") {
		t.Errorf("books output missing Gen: %q", text[:min(200, len(text))])
	}
}

func TestServe_UnknownMethod(t *testing.T) {
	server := newTestServer(mcp.Dependencies{})
	msg := `{"jsonrpc":"2.0","id":99,"method":"nonexistent"}`
	responses := runMessages(t, server, msg)
	if len(responses) != 1 {
		t.Fatalf("want 1 response, got %d", len(responses))
	}
	errObj, ok := responses[0]["error"].(map[string]any)
	if !ok {
		t.Fatalf("expected error object, got: %v", responses[0])
	}
	code := int(errObj["code"].(float64))
	if code != -32601 {
		t.Errorf("error code = %d, want -32601", code)
	}
}

func TestServe_Notification_NoResponse(t *testing.T) {
	// A notification (no id field) must produce no response.
	server := newTestServer(mcp.Dependencies{})
	// Mix: notification then a real request.
	notification := `{"jsonrpc":"2.0","method":"notifications/initialized"}`
	request := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	responses := runMessages(t, server, notification, request)
	// Only the ping should get a response.
	if len(responses) != 1 {
		t.Fatalf("want 1 response (for ping only), got %d", len(responses))
	}
	if id, _ := responses[0]["id"].(float64); id != 1 {
		t.Errorf("response id = %v, want 1", responses[0]["id"])
	}
}

func TestServe_ParseError(t *testing.T) {
	server := newTestServer(mcp.Dependencies{})
	msg := `not valid json`
	responses := runMessages(t, server, msg)
	if len(responses) != 1 {
		t.Fatalf("want 1 response, got %d", len(responses))
	}
	errObj, ok := responses[0]["error"].(map[string]any)
	if !ok {
		t.Fatalf("expected error: %v", responses[0])
	}
	if int(errObj["code"].(float64)) != -32700 {
		t.Errorf("want -32700 parse error, got %v", errObj["code"])
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
