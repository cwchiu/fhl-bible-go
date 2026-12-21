package mcp_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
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
	info, _ := result["serverInfo"].(map[string]any)
	if v, _ := info["version"].(string); v == "" || v == "0.1" {
		t.Errorf("serverInfo.version = %q, want buildinfo version (not hardcoded 0.1)", v)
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
	if len(tools) != 10 {
		t.Errorf("want 10 tools, got %d", len(tools))
	if len(tools) != 12 {
		t.Errorf("want 12 tools, got %d", len(tools))
	}
	names := make([]string, len(tools))
	for i, tt := range tools {
		m := tt.(map[string]any)
		names[i] = m["name"].(string)
	}
	want := []string{"verse", "books", "commentary", "words", "search", "dict", "versions", "commentary_search", "topic", "apocrypha"}
	want := []string{"verse", "books", "commentary", "words", "search", "dict", "versions", "commentary_search", "topic", "apocrypha", "apostolic_fathers", "places"}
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

// ---------------------------------------------------------------------------
// Streamable HTTP transport tests (MCP 2025-03-26, stateless)
// ---------------------------------------------------------------------------

func TestStreamable_Initialize(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	server := newTestServer(mcp.Dependencies{Timeout: 5 * time.Second})
	ts := httptest.NewServer(server.NewStreamableHTTPHandler(ctx))
	defer ts.Close()

	resp := postJSON(t, ts.URL+"/mcp", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	res, _ := result["result"].(map[string]any)
	if v, _ := res["protocolVersion"].(string); v != "2025-03-26" {
		t.Errorf("protocolVersion = %q, want 2025-03-26", v)
	}
}

func TestStreamable_ToolsList(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	server := newTestServer(mcp.Dependencies{Timeout: 5 * time.Second})
	ts := httptest.NewServer(server.NewStreamableHTTPHandler(ctx))
	defer ts.Close()

	resp := postJSON(t, ts.URL+"/mcp", `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	defer resp.Body.Close()

	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	res, _ := result["result"].(map[string]any)
	tools, _ := res["tools"].([]any)
	if len(tools) != 10 {
		t.Errorf("want 10 tools, got %d", len(tools))
	if len(tools) != 12 {
		t.Errorf("want 12 tools, got %d", len(tools))
	}
}

func TestStreamable_ToolsCall_Books(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	server := newTestServer(mcp.Dependencies{Timeout: 5 * time.Second})
	ts := httptest.NewServer(server.NewStreamableHTTPHandler(ctx))
	defer ts.Close()

	resp := postJSON(t, ts.URL+"/mcp",
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"books","arguments":{}}}`)
	defer resp.Body.Close()

	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	res, _ := result["result"].(map[string]any)
	if res["isError"] == true {
		t.Errorf("unexpected isError=true: %v", res)
	}
	content, _ := res["content"].([]any)
	if len(content) == 0 {
		t.Fatal("empty content")
	}
	text, _ := content[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, "Gen") {
		t.Errorf("books missing Gen in output")
	}
}

func TestStreamable_Notification_202(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	server := newTestServer(mcp.Dependencies{})
	ts := httptest.NewServer(server.NewStreamableHTTPHandler(ctx))
	defer ts.Close()

	// Notification (no id) must return 202 with no body.
	resp := postJSON(t, ts.URL+"/mcp", `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Errorf("notification status = %d, want 202", resp.StatusCode)
	}
}

func TestStreamable_Stateless(t *testing.T) {
	// Each POST is fully independent — no session needed.
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	server := newTestServer(mcp.Dependencies{Timeout: 5 * time.Second})
	ts := httptest.NewServer(server.NewStreamableHTTPHandler(ctx))
	defer ts.Close()

	// Two separate clients, no prior SSE connection, both succeed.
	for i := 1; i <= 2; i++ {
		resp := postJSON(t, ts.URL+"/mcp",
			fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/list"}`, i))
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("request %d: status = %d, want 200", i, resp.StatusCode)
		}
	}
}

func postJSON(t *testing.T, url, body string) *http.Response {
	t.Helper()
	resp, err := http.Post(url, "application/json", strings.NewReader(body)) //nolint:noctx
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	return resp
}

// ---------------------------------------------------------------------------
// HTTP+SSE transport tests
// ---------------------------------------------------------------------------

func TestServeHTTP_Initialize(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	server := newTestServer(mcp.Dependencies{Timeout: 5 * time.Second})
	ts := httptest.NewServer(server.NewHTTPHandler(ctx))
	t.Cleanup(func() { cancel(); ts.CloseClientConnections(); ts.Close() })

	sessionID, sseEvents := connectSSE(t, ts.URL+"/sse")

	resp := postMessage(t, ts.URL+"/message?sessionId="+sessionID,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("POST /message status = %d, want 202", resp.StatusCode)
	}

	msg := waitSSEMessage(t, sseEvents, 2*time.Second)
	var result map[string]any
	if err := json.Unmarshal([]byte(msg), &result); err != nil {
		t.Fatalf("unmarshal: %v\nraw: %s", err, msg)
	}
	res, _ := result["result"].(map[string]any)
	if v, _ := res["protocolVersion"].(string); v != "2024-11-05" {
		t.Errorf("protocolVersion = %q, want 2024-11-05", v)
	}
}

func TestServeHTTP_ToolsList(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	server := newTestServer(mcp.Dependencies{Timeout: 5 * time.Second})
	ts := httptest.NewServer(server.NewHTTPHandler(ctx))
	t.Cleanup(func() { cancel(); ts.CloseClientConnections(); ts.Close() })

	sessionID, sseEvents := connectSSE(t, ts.URL+"/sse")

	postMessage(t, ts.URL+"/message?sessionId="+sessionID,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`).Body.Close()

	msg := waitSSEMessage(t, sseEvents, 2*time.Second)
	var result map[string]any
	json.Unmarshal([]byte(msg), &result)
	res, _ := result["result"].(map[string]any)
	tools, _ := res["tools"].([]any)
	if len(tools) != 10 {
		t.Errorf("want 10 tools, got %d", len(tools))
	if len(tools) != 12 {
		t.Errorf("want 12 tools, got %d", len(tools))
	}
}

func TestServeHTTP_UnknownSession(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	server := newTestServer(mcp.Dependencies{})
	ts := httptest.NewServer(server.NewHTTPHandler(ctx))
	t.Cleanup(func() { cancel(); ts.CloseClientConnections(); ts.Close() })

	resp := postMessage(t, ts.URL+"/message?sessionId=nosuchsession",
		`{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("want 404 for unknown session, got %d", resp.StatusCode)
	}
}

func TestServeHTTP_Notification_NoSSEMessage(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	server := newTestServer(mcp.Dependencies{})
	ts := httptest.NewServer(server.NewHTTPHandler(ctx))
	t.Cleanup(func() { cancel(); ts.CloseClientConnections(); ts.Close() })

	sessionID, sseEvents := connectSSE(t, ts.URL+"/sse")

	// Send notification (no id) — server must not push an SSE message.
	postMessage(t, ts.URL+"/message?sessionId="+sessionID,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`).Body.Close()

	// Send a real request; we should receive exactly one SSE message (the ping).
	postMessage(t, ts.URL+"/message?sessionId="+sessionID,
		`{"jsonrpc":"2.0","id":1,"method":"ping"}`).Body.Close()

	msg := waitSSEMessage(t, sseEvents, 2*time.Second)
	var result map[string]any
	json.Unmarshal([]byte(msg), &result)
	if result["error"] != nil {
		t.Errorf("unexpected error in ping response: %v", result["error"])
	}

	// No second message should arrive within a short window.
	select {
	case extra := <-sseEvents:
		t.Errorf("unexpected second SSE message: %s", extra)
	case <-time.After(100 * time.Millisecond):
	}
}

// ---------------------------------------------------------------------------
// HTTP test helpers
// ---------------------------------------------------------------------------

// connectSSE opens an SSE connection and returns (sessionID, message channel).
func connectSSE(t *testing.T, url string) (string, <-chan string) {
	t.Helper()
	resp, err := http.Get(url) //nolint:noctx
	if err != nil {
		t.Fatalf("GET /sse: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		t.Fatalf("GET /sse status = %d", resp.StatusCode)
	}

	ch := make(chan string, 16)

	// Read the first event: endpoint (contains the session ID).
	scanner := bufio.NewScanner(resp.Body)
	var sessionID string
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "data: /message?sessionId=") {
			sessionID = strings.TrimPrefix(line, "data: /message?sessionId=")
			break
		}
	}
	if sessionID == "" {
		resp.Body.Close()
		t.Fatal("did not receive endpoint event from SSE")
	}

	// Continue reading SSE messages in background.
	t.Cleanup(func() { resp.Body.Close() })
	go func() {
		defer close(ch)
		var dataLines []string
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "data: ") {
				dataLines = append(dataLines, strings.TrimPrefix(line, "data: "))
			} else if line == "" && len(dataLines) > 0 {
				ch <- strings.Join(dataLines, "\n")
				dataLines = nil
			}
		}
	}()

	return sessionID, ch
}

// postMessage sends a JSON-RPC POST request and returns the response.
func postMessage(t *testing.T, url, body string) *http.Response {
	t.Helper()
	resp, err := http.Post(url, "application/json", strings.NewReader(body)) //nolint:noctx
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	return resp
}

// waitSSEMessage waits up to timeout for the next message from the SSE channel.
func waitSSEMessage(t *testing.T, ch <-chan string, timeout time.Duration) string {
	t.Helper()
	select {
	case msg, ok := <-ch:
		if !ok {
			t.Fatal("SSE channel closed before message received")
		}
		return msg
	case <-time.After(timeout):
		t.Fatal("timed out waiting for SSE message")
	}
	return ""
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// --- search tool tests ---

type fakeSearchFetcher struct {
	gotQuery fhl.SEQuery
}

func (f *fakeSearchFetcher) FetchSearch(_ context.Context, q fhl.SEQuery) (fhl.SEResponse, error) {
	f.gotQuery = q
	return fhl.SEResponse{
		Status: "success", Orig: "0", Key: q.Query, RecordCount: 1,
		Records: []fhl.SearchRec{
			{ID: 23210, Chinese: "太", English: "Matt", Chapter: 3, Verse: 17, BibleText: "這是我的愛子"},
		},
	}, nil
}

func TestServe_ToolsCall_Search(t *testing.T) {
	fake := &fakeSearchFetcher{}
	server := newTestServer(mcp.Dependencies{SearchFetcher: fake})
	msg := `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"search","arguments":{"query":"愛","range":"nt"}}}`
	responses := runMessages(t, server, msg)
	if len(responses) != 1 {
		t.Fatalf("want 1 response, got %d", len(responses))
	}
	result, ok := responses[0]["result"].(map[string]any)
	if !ok {
		t.Fatalf("missing result: %v", responses[0])
	}
	if isErr, _ := result["isError"].(bool); isErr {
		t.Fatalf("search tool returned error: %v", result)
	}
	content, ok := result["content"].([]any)
	if !ok || len(content) != 1 {
		t.Fatalf("unexpected content: %v", result)
	}
	text, _ := content[0].(map[string]any)["text"].(string)
	var decoded fhl.SEResponse
	if err := json.Unmarshal([]byte(text), &decoded); err != nil {
		t.Fatalf("search tool must return JSON: %v (text: %q)", err, text)
	}
	if decoded.RecordCount != 1 || len(decoded.Records) != 1 {
		t.Errorf("unexpected search response: %+v", decoded)
	}
	if fake.gotQuery.Version != "unv" || fake.gotQuery.Limit != 100 || fake.gotQuery.Range != fhl.SearchRangeNT {
		t.Errorf("unexpected query defaults: %+v", fake.gotQuery)
	}
}

func TestServe_ToolsCall_SearchInvalidArgs(t *testing.T) {
	server := newTestServer(mcp.Dependencies{SearchFetcher: &fakeSearchFetcher{}})
	for _, args := range []string{
		`{}`,
		`{"query":"agape","orig":"greek"}`,
		`{"query":"愛","range":"nt","from_book":40,"to_book":66}`,
		`{"query":"愛","count_only":true,"index_only":true}`,
	} {
		msg := fmt.Sprintf(`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"search","arguments":%s}}`, args)
		responses := runMessages(t, server, msg)
		result, ok := responses[0]["result"].(map[string]any)
		if !ok {
			t.Fatalf("args %s: missing result: %v", args, responses[0])
		}
		if isErr, _ := result["isError"].(bool); !isErr {
			t.Errorf("args %s: want isError true, got: %v", args, result)
		}
	}
}

type fakeDictFetcher struct{}

func (f *fakeDictFetcher) FetchDict(_ context.Context, q fhl.SDQuery) (fhl.SDResponse, error) {
	return fhl.SDResponse{
		Status:      "success",
		RecordCount: 1,
		Records: []fhl.DictRec{{
			SN: "00026", DicText: "愛", DicType: q.Testament, Original: "ἀγάπη",
		}},
	}, nil
}

func TestServe_ToolsCall_Dict(t *testing.T) {
	deps := mcp.Dependencies{DictFetcher: &fakeDictFetcher{}, Timeout: 5 * time.Second}
	server := newTestServer(deps)
	msg := `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"dict","arguments":{"sn":26,"testament":"nt"}}}`
	responses := runMessages(t, server, msg)
	if len(responses) != 1 {
		t.Fatalf("want 1 response, got %d", len(responses))
	}
	result, ok := responses[0]["result"].(map[string]any)
	if !ok {
		t.Fatalf("expected result, got: %v", responses[0])
	}
	if result["isError"] == true {
		t.Errorf("unexpected isError=true in result %v", result)
	}
	content := result["content"].([]any)
	text := content[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, `"sn": "00026"`) {
		t.Errorf("want JSON dict entry, got: %q", text)
	}
}

func TestServe_ToolsCall_DictInvalidArgs(t *testing.T) {
	deps := mcp.Dependencies{DictFetcher: &fakeDictFetcher{}, Timeout: 5 * time.Second}
	server := newTestServer(deps)
	for _, args := range []string{`{"sn":0}`, `{"sn":26,"testament":"xx"}`,
		`{"sn":"H26","testament":"nt"}`, `{"sn":"X26"}`, `{"sn":"G"}`} {
		msg := `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"dict","arguments":` + args + `}}`
		responses := runMessages(t, server, msg)
		result, ok := responses[0]["result"].(map[string]any)
		if !ok || result["isError"] != true {
			t.Errorf("args %s: want isError result, got %v", args, responses[0])
		}
	}
}

func TestServe_ToolsCall_DictPrefix(t *testing.T) {
	deps := mcp.Dependencies{DictFetcher: &fakeDictFetcher{}, Timeout: 5 * time.Second}
	server := newTestServer(deps)
	for _, args := range []string{`{"sn":"G26"}`, `{"sn":"h26"}`, `{"sn":"26","testament":"ot"}`} {
		msg := `{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"dict","arguments":` + args + `}}`
		responses := runMessages(t, server, msg)
		result, ok := responses[0]["result"].(map[string]any)
		if !ok || result["isError"] == true {
			t.Errorf("args %s: want success, got %v", args, responses[0])
		}
	}
}

type fakeCommentaryFetcher struct {
	last fhl.SCQuery
}

func (f *fakeCommentaryFetcher) FetchCommentary(_ context.Context, q fhl.SCQuery) (fhl.SCResponse, error) {
	f.last = q
	return fhl.SCResponse{
		Status: "success", RecordCount: 1,
		Records: []fhl.CommentaryRec{{Title: "串珠", BookName: "串珠", ComText: "創 1:2"}},
	}, nil
}

func (f *fakeCommentaryFetcher) FetchCommentarySources(_ context.Context, _ bool) (fhl.SCValidBookResponse, error) {
	return fhl.SCValidBookResponse{
		Status: "success", RecordCount: 1,
		Records: []fhl.CommentarySource{{ID: 4, Name: "串珠"}},
	}, nil
}

func TestServe_ToolsCall_CommentarySources(t *testing.T) {
	fake := &fakeCommentaryFetcher{}
	server := newTestServer(mcp.Dependencies{CommentaryFetcher: fake, Timeout: 5 * time.Second})
	msg := `{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"commentary","arguments":{"book":1,"chapter":1,"verse":2,"sources":[4]}}}`
	responses := runMessages(t, server, msg)
	result, ok := responses[0]["result"].(map[string]any)
	if !ok || result["isError"] == true {
		t.Fatalf("unexpected result %v", responses[0])
	}
	if len(fake.last.Sources) != 1 || fake.last.Sources[0] != 4 {
		t.Errorf("unexpected sources %+v", fake.last.Sources)
	}
}

func TestServe_ToolsCall_CommentaryListSources(t *testing.T) {
	server := newTestServer(mcp.Dependencies{CommentaryFetcher: &fakeCommentaryFetcher{}, Timeout: 5 * time.Second})
	msg := `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"commentary","arguments":{"list_sources":true}}}`
	responses := runMessages(t, server, msg)
	result, ok := responses[0]["result"].(map[string]any)
	if !ok || result["isError"] == true {
		t.Fatalf("unexpected result %v", responses[0])
	}
	content := result["content"].([]any)
	text := content[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, `"name": "串珠"`) {
		t.Errorf("want JSON source list, got: %q", text)
	}

	// Conflict: list_sources with book is an error.
	msg = `{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"commentary","arguments":{"list_sources":true,"book":1}}}`
	responses = runMessages(t, server, msg)
	result, ok = responses[0]["result"].(map[string]any)
	if !ok || result["isError"] != true {
		t.Errorf("want isError for conflicting args, got %v", responses[0])
	}
}

type fakeCommentarySearchFetcher struct {
	last fhl.SSCQuery
	err  error
}

func (f *fakeCommentarySearchFetcher) FetchCommentarySearch(_ context.Context, q fhl.SSCQuery) (fhl.SSCResponse, error) {
	f.last = q
	if f.err != nil {
		return fhl.SSCResponse{}, f.err
	}
	return fhl.SSCResponse{
		Status: "success", RecordCount: 1,
		Records: []fhl.CommentarySearchRec{
			{Title: "馬可福音 1章29節 到 1章31節", Tag: 3, BookName: "信望愛站註釋",
				ChineseF: "馬可福音", Engs: "Mark", BeginChapter: 1, BeginVerse: 29, EndChapter: 1, EndVerse: 31},
		},
	}, nil
}

func TestServe_ToolsCall_CommentarySearch(t *testing.T) {
	fake := &fakeCommentarySearchFetcher{}
	server := newTestServer(mcp.Dependencies{CommentarySearchFetcher: fake, Timeout: 5 * time.Second})
	msg := `{"jsonrpc":"2.0","id":11,"method":"tools/call","params":{"name":"commentary_search","arguments":{"query":"恩典"}}}`
	responses := runMessages(t, server, msg)
	result, ok := responses[0]["result"].(map[string]any)
	if !ok || result["isError"] == true {
		t.Fatalf("unexpected result %v", responses[0])
	}
	if len(fake.last.Sources) != 1 || fake.last.Sources[0] != 3 {
		t.Errorf("default sources must be [3], got %v", fake.last.Sources)
	}
	content := result["content"].([]any)
	text := content[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, `"total": 1`) || !strings.Contains(text, `"limit": 50`) ||
		!strings.Contains(text, `"engs": "Mark"`) {
		t.Errorf("want JSON page with total/limit/record, got: %q", text)
	}
}

func TestServe_ToolsCall_CommentarySearchInvalidArgs(t *testing.T) {
	server := newTestServer(mcp.Dependencies{CommentarySearchFetcher: &fakeCommentarySearchFetcher{}, Timeout: 5 * time.Second})
	for _, args := range []string{`{}`, `{"query":"恩典","limit":501}`, `{"query":"恩典","offset":-1}`,
		`{"query":"恩典","sources":[3,3]}`} {
		msg := `{"jsonrpc":"2.0","id":12,"method":"tools/call","params":{"name":"commentary_search","arguments":` + args + `}}`
		responses := runMessages(t, server, msg)
		result, ok := responses[0]["result"].(map[string]any)
		if !ok || result["isError"] != true {
			t.Errorf("args %s: want isError result, got %v", args, responses[0])
		}
	}
}

func TestServe_ToolsCall_Versions(t *testing.T) {
	server := newTestServer(mcp.Dependencies{Timeout: 5 * time.Second})
	msg := `{"jsonrpc":"2.0","id":11,"method":"tools/call","params":{"name":"versions","arguments":{"category":"原文"}}}`
	responses := runMessages(t, server, msg)
	result, ok := responses[0]["result"].(map[string]any)
	if !ok || result["isError"] == true {
		t.Fatalf("unexpected result %v", responses[0])
	}
	content := result["content"].([]any)
	text := content[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, `"code": "bhs"`) || !strings.Contains(text, `"code": "org"`) {
		t.Errorf("want bhs and org in 原文 JSON, got: %q", text)
	}
}

func TestToolsList_VersionEnum(t *testing.T) {
	server := newTestServer(mcp.Dependencies{})
	responses := runMessages(t, server, `{"jsonrpc":"2.0","id":12,"method":"tools/list"}`)
	result := responses[0]["result"].(map[string]any)
	tools := result["tools"].([]any)
	for _, name := range []string{"verse", "search"} {
		found := false
		for _, tt := range tools {
			m := tt.(map[string]any)
			if m["name"] != name {
				continue
			}
			found = true
			props := m["inputSchema"].(map[string]any)["properties"].(map[string]any)
			enum := props["version"].(map[string]any)["enum"].([]any)
			codes := map[string]bool{}
			for _, e := range enum {
				codes[e.(string)] = true
			}
			if !codes["niv2011"] || !codes["org"] {
				t.Errorf("%s version enum missing niv2011/org (len %d)", name, len(enum))
			}
		}
		if !found {
			t.Errorf("tool %q not found", name)
		}
	}
}

type fakeTopicFetcher struct {
	last fhl.STQuery
	err  error
}

func (f *fakeTopicFetcher) FetchTopic(_ context.Context, q fhl.STQuery) (fhl.STResponse, error) {
	f.last = q
	if f.err != nil {
		return fhl.STResponse{}, f.err
	}
	return fhl.STResponse{
		Status: "success", RecordCount: 1,
		Records: []fhl.TopicRec{
			{Book: 2, ID: "T0000191", Topic: "信心", Text: " - 是所望之事的實底 #來 11:1|"},
		},
	}, nil
}

func TestServe_ToolsCall_Topic(t *testing.T) {
	fake := &fakeTopicFetcher{}
	server := newTestServer(mcp.Dependencies{TopicFetcher: fake, Timeout: 5 * time.Second})
	msg := `{"jsonrpc":"2.0","id":21,"method":"tools/call","params":{"name":"topic","arguments":{"query":"信心"}}}`
	responses := runMessages(t, server, msg)
	result, ok := responses[0]["result"].(map[string]any)
	if !ok || result["isError"] == true {
		t.Fatalf("unexpected result %v", responses[0])
	}
	if fake.last.Book != fhl.TopicTorreyZH || fake.last.Keyword != "信心" {
		t.Errorf("default book must be torrey-zh, got %+v", fake.last)
	}
	content := result["content"].([]any)
	text := content[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, `"total": 1`) || !strings.Contains(text, `"limit": 10`) ||
		!strings.Contains(text, `"topic": "信心"`) {
		t.Errorf("want JSON page with total/limit/record, got: %q", text)
	}
}

func TestServe_ToolsCall_TopicListAndInvalidArgs(t *testing.T) {
	fake := &fakeTopicFetcher{}
	server := newTestServer(mcp.Dependencies{TopicFetcher: fake, Timeout: 5 * time.Second})
	msg := `{"jsonrpc":"2.0","id":22,"method":"tools/call","params":{"name":"topic","arguments":{"list":true,"book":"all"}}}`
	responses := runMessages(t, server, msg)
	result, ok := responses[0]["result"].(map[string]any)
	if !ok || result["isError"] == true {
		t.Fatalf("unexpected list result %v", responses[0])
	}
	if !fake.last.List || fake.last.Book != fhl.TopicAll {
		t.Errorf("unexpected list query: %+v", fake.last)
	}
	content := result["content"].([]any)
	text := content[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, `"limit": 0`) {
		t.Errorf("list default limit must be 0 (all), got: %q", text)
	}

	for _, args := range []string{`{}`, `{"query":"信心","id":191}`, `{"query":"信心","book":"torrey"}`,
		`{"query":"信心","limit":-1}`, `{"query":"信心","offset":-1}`} {
		msg := `{"jsonrpc":"2.0","id":23,"method":"tools/call","params":{"name":"topic","arguments":` + args + `}}`
		responses := runMessages(t, server, msg)
		result, ok := responses[0]["result"].(map[string]any)
		if !ok || result["isError"] != true {
			t.Errorf("args %s: want isError result, got %v", args, responses[0])
		}
	}
}

type fakeReferenceFetcher struct {
	last fhl.QSBQuery
	err  error
}

func (f *fakeReferenceFetcher) FetchReference(_ context.Context, q fhl.QSBQuery) (fhl.QSBResponse, error) {
	f.last = q
	if f.err != nil {
		return fhl.QSBResponse{}, f.err
	}
	return fhl.QSBResponse{
		Status: "success", RecordCount: 1,
		Records: []fhl.Verse{{English: "John", Chinese: "約", Chapter: 3, Verse: 16, BibleText: "神愛世人"}},
	}, nil
}

func TestServe_ToolsCall_VerseRef(t *testing.T) {
	fake := &fakeReferenceFetcher{}
	server := newTestServer(mcp.Dependencies{ReferenceFetcher: fake, Timeout: 5 * time.Second})
	msg := `{"jsonrpc":"2.0","id":31,"method":"tools/call","params":{"name":"verse","arguments":{"ref":"約 3:16"}}}`
	responses := runMessages(t, server, msg)
	result, ok := responses[0]["result"].(map[string]any)
	if !ok || result["isError"] == true {
		t.Fatalf("unexpected result %v", responses[0])
	}
	if fake.last.Ref != "約 3:16" {
		t.Errorf("unexpected ref query: %+v", fake.last)
	}
	content := result["content"].([]any)
	text := content[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, "約 3:16 神愛世人") {
		t.Errorf("want ref verse text, got: %q", text)
	}

	for _, args := range []string{
		`{"ref":"約 3:16","book":43}`,
		`{"ref":"約 3:16","chapter":3}`,
		`{"ref":"約 3:16","verse":"16"}`,
		`{"ref":"約 3:16","strong":true}`,
		`{"ref":"約 3:16","simplified":true}`,
	} {
		msg := `{"jsonrpc":"2.0","id":32,"method":"tools/call","params":{"name":"verse","arguments":` + args + `}}`
		responses := runMessages(t, server, msg)
		result, ok := responses[0]["result"].(map[string]any)
		if !ok || result["isError"] != true {
			t.Errorf("args %s: want isError result, got %v", args, responses[0])
		}
	}
}

type fakeDictKeywordFetcher struct{}

func (f *fakeDictKeywordFetcher) FetchDictKeyword(_ context.Context, q fhl.DictKeywordQuery) (fhl.DictKeywordResponse, error) {
	return fhl.DictKeywordResponse{
		Testament: q.Testament, Keyword: q.Keyword,
		Sections: []fhl.DictKeywordSection{{Source: "fhl-zh", Name: "信望愛中文新約字典", Total: 1,
			Entries: []fhl.DictKeywordEntry{{SN: "00026", Summary: "26 agape 愛"}}}},
	}, nil
}

func TestServe_ToolsCall_DictKeyword(t *testing.T) {
	deps := mcp.Dependencies{DictFetcher: &fakeDictFetcher{}, DictKeywordFetcher: &fakeDictKeywordFetcher{}, Timeout: 5 * time.Second}
	server := newTestServer(deps)
	msg := `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"dict","arguments":{"keyword":"愛","limit":3}}}`
	responses := runMessages(t, server, msg)
	result, ok := responses[0]["result"].(map[string]any)
	if !ok || result["isError"] == true {
		t.Fatalf("want success, got %v", responses[0])
	}
	text := result["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, `"source": "fhl-zh"`) {
		t.Errorf("want keyword JSON with source, got %q", text)
	}
	for _, args := range []string{`{"keyword":"愛","sn":"G26"}`, `{"keyword":"愛","simplified":true}`, `{}`} {
		msg := `{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"dict","arguments":` + args + `}}`
		responses := runMessages(t, server, msg)
		result, ok := responses[0]["result"].(map[string]any)
		if !ok || result["isError"] != true {
			t.Errorf("args %s: want isError, got %v", args, responses[0])
		}
	}
}

type fakeDictTopFetcher struct{}

func (f *fakeDictTopFetcher) FetchDictTop(_ context.Context, q fhl.DictTopQuery) (fhl.DictTopResponse, error) {
	return fhl.DictTopResponse{
		Testament: q.Testament, Top: q.Top,
		Entries: []fhl.DictTopEntry{{Rank: 1, Word: "καί", Gloss: "並且", Count: 9082}},
	}, nil
}

func TestServe_ToolsCall_DictTop(t *testing.T) {
	deps := mcp.Dependencies{DictFetcher: &fakeDictFetcher{}, DictTopFetcher: &fakeDictTopFetcher{}, Timeout: 5 * time.Second}
	server := newTestServer(deps)
	msg := `{"jsonrpc":"2.0","id":11,"method":"tools/call","params":{"name":"dict","arguments":{"top":5,"testament":"ot"}}}`
	responses := runMessages(t, server, msg)
	result, ok := responses[0]["result"].(map[string]any)
	if !ok || result["isError"] == true {
		t.Fatalf("want success, got %v", responses[0])
	}
	text := result["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, `"count": 9082`) {
		t.Errorf("want top JSON with count, got %q", text)
	}
	for _, args := range []string{`{"top":2000}`, `{"top":5,"sn":"G26"}`, `{"top":5,"keyword":"愛"}`} {
		msg := `{"jsonrpc":"2.0","id":12,"method":"tools/call","params":{"name":"dict","arguments":` + args + `}}`
		responses := runMessages(t, server, msg)
		result, ok := responses[0]["result"].(map[string]any)
		if !ok || result["isError"] != true {
			t.Errorf("args %s: want isError, got %v", args, responses[0])
		}
	}
}

type fakeApocryphaFetcher struct {
	lastRead   fhl.QSubQuery
	lastSearch fhl.SESubQuery
	err        error
}

func (f *fakeApocryphaFetcher) FetchApocrypha(_ context.Context, q fhl.QSubQuery) (fhl.QSubResponse, error) {
	f.lastRead = q
	if f.err != nil {
		return fhl.QSubResponse{}, f.err
	}
	return fhl.QSubResponse{
		Status: "success", RecordCount: 1, Version: "c1933",
		Records: []fhl.ApocryphaVerse{
			{English: "1Mc", Chinese: "馬一", Chapter: 1, Verse: 1, BibleText: "亞歷山大之後"},
		},
	}, nil
}

func (f *fakeApocryphaFetcher) FetchApocryphaSearch(_ context.Context, q fhl.SESubQuery) (fhl.SESubResponse, error) {
	f.lastSearch = q
	if f.err != nil {
		return fhl.SESubResponse{}, f.err
	}
	return fhl.SESubResponse{
		Status: "success", RecordCount: 1,
		Records: []fhl.SearchRec{
			{ID: 1, Chinese: "馬一", English: "1Mc", Chapter: 1, Verse: 1, BibleText: "敬畏耶和華"},
		},
	}, nil
}

func apocryphaToolText(t *testing.T, server *mcp.Server, args string) string {
	t.Helper()
	msg := `{"jsonrpc":"2.0","id":31,"method":"tools/call","params":{"name":"apocrypha","arguments":` + args + `}}`
	responses := runMessages(t, server, msg)
	result, ok := responses[0]["result"].(map[string]any)
	if !ok || result["isError"] == true {
		t.Fatalf("unexpected apocrypha result %v", responses[0])
	}
	content := result["content"].([]any)
	return content[0].(map[string]any)["text"].(string)
}

func TestServe_ToolsCall_ApocryphaRead(t *testing.T) {
	fake := &fakeApocryphaFetcher{}
	server := newTestServer(mcp.Dependencies{ApocryphaFetcher: fake, Timeout: 5 * time.Second})
	text := apocryphaToolText(t, server, `{"book":"1Mc","chapter":1,"verse":"1"}`)
	if fake.lastRead.BookID != 101 || fake.lastRead.Chapter != 1 ||
		fake.lastRead.Verse != "1" || fake.lastRead.Version != "c1933" {
		t.Errorf("unexpected read query: %+v", fake.lastRead)
	}
	if !strings.Contains(text, `"chineses": "馬一"`) || !strings.Contains(text, "亞歷山大之後") {
		t.Errorf("want JSON verse, got: %q", text)
	}
}

func TestServe_ToolsCall_ApocryphaSearchAndList(t *testing.T) {
	fake := &fakeApocryphaFetcher{}
	server := newTestServer(mcp.Dependencies{ApocryphaFetcher: fake, Timeout: 5 * time.Second})

	text := apocryphaToolText(t, server,
		`{"query":"敬畏","from_book":"馬一","to_book":"多比傳","limit":2,"simplified":true}`)
	if fake.lastSearch.RangeFrom != 101 || fake.lastSearch.RangeTo != 103 ||
		fake.lastSearch.Limit != 2 || !fake.lastSearch.Simplified {
		t.Errorf("unexpected search query: %+v", fake.lastSearch)
	}
	if !strings.Contains(text, `"record_count": 1`) || !strings.Contains(text, "敬畏耶和華") {
		t.Errorf("want JSON search results, got: %q", text)
	}

	text = apocryphaToolText(t, server, `{"list_books":true}`)
	for _, want := range []string{`"id": 101`, "瑪喀比傳上卷", `"id": 115`, "以斯帖補編", `"engs": "Re"`} {
		if !strings.Contains(text, want) {
			t.Errorf("list_books JSON missing %q: %q", want, text)
		}
	}
}

func TestServe_ToolsCall_ApocryphaInvalidArgs(t *testing.T) {
	server := newTestServer(mcp.Dependencies{ApocryphaFetcher: &fakeApocryphaFetcher{}, Timeout: 5 * time.Second})
	for _, args := range []string{
		`{}`,
		`{"book":"馬一","chapter":1,"query":"敬畏"}`,
		`{"list_books":true,"query":"敬畏"}`,
		`{"book":"創","chapter":1}`,
		`{"book":"馬一"}`,
		`{"book":"馬一","chapter":1,"simplified":true}`,
		`{"query":"敬畏","from_book":"馬一"}`,
		`{"query":"敬畏","from_book":"比","to_book":"馬一"}`,
		`{"query":"敬畏","version":"unv"}`,
		`{"query":"敬畏","count_only":true,"index_only":true}`,
	} {
		msg := `{"jsonrpc":"2.0","id":32,"method":"tools/call","params":{"name":"apocrypha","arguments":` + args + `}}`
		responses := runMessages(t, server, msg)
		result, ok := responses[0]["result"].(map[string]any)
		if !ok || result["isError"] != true {
			t.Errorf("args %s: want isError result, got %v", args, responses[0])
		}
	}
}

func TestServe_ToolsCall_ApocryphaCountOnlyNoDefaultLimit(t *testing.T) {
	fake := &fakeApocryphaFetcher{}
	server := newTestServer(mcp.Dependencies{ApocryphaFetcher: fake, Timeout: 5 * time.Second})
	apocryphaToolText(t, server, `{"query":"敬畏","count_only":true}`)
	if fake.lastSearch.Limit != 0 || !fake.lastSearch.CountOnly {
		t.Errorf("count_only must omit the default limit, got %+v", fake.lastSearch)
	}
}

type fakeAFFetcher struct {
	lastRead   fhl.QAFQuery
	lastSearch fhl.SEAFQuery
}

func (f *fakeAFFetcher) FetchApostolicFathers(_ context.Context, q fhl.QAFQuery) (fhl.QAFResponse, error) {
	f.lastRead = q
	return fhl.QAFResponse{
		Status: "success", RecordCount: 1, Version: "afhuang",
		Records: []fhl.ApostolicFathersVerse{
			{English: "1 Clem.", Chinese: "革利免一書", Chapter: 1, Verse: 1, BibleText: "弟兄們"},
		},
	}, nil
}

func (f *fakeAFFetcher) FetchApostolicFathersSearch(_ context.Context, q fhl.SEAFQuery) (fhl.SEAFResponse, error) {
	f.lastSearch = q
	return fhl.SEAFResponse{
		Status: "success", RecordCount: 1,
		Records: []fhl.SearchRec{
			{ID: 0, Chinese: "黑馬牧人書", English: "Herm.", Chapter: 0, Verse: 0, BibleText: "導論"},
		},
	}, nil
}

func afToolText(t *testing.T, server *mcp.Server, args string) string {
	t.Helper()
	msg := `{"jsonrpc":"2.0","id":41,"method":"tools/call","params":{"name":"apostolic_fathers","arguments":` + args + `}}`
	responses := runMessages(t, server, msg)
	result, ok := responses[0]["result"].(map[string]any)
	if !ok || result["isError"] == true {
		t.Fatalf("unexpected apostolic_fathers result %v", responses[0])
	}
	content := result["content"].([]any)
	return content[0].(map[string]any)["text"].(string)
}

func TestServe_ToolsCall_ApostolicFathers(t *testing.T) {
	fake := &fakeAFFetcher{}
	server := newTestServer(mcp.Dependencies{ApostolicFathersFetcher: fake, Timeout: 5 * time.Second})
	text := afToolText(t, server, `{"book":"1 Clem.","chapter":1,"verse":"1"}`)
	if fake.lastRead.BookID != 201 || !strings.Contains(text, "弟兄們") {
		t.Errorf("read: query %+v text %q", fake.lastRead, text)
	}
	text = afToolText(t, server, `{"query":"敬畏","from_book":"革利免一書","to_book":"革利免二書","limit":2}`)
	if fake.lastSearch.RangeFrom != 201 || fake.lastSearch.RangeTo != 202 {
		t.Errorf("search query: %+v", fake.lastSearch)
	}
	text = afToolText(t, server, `{"list_books":true}`)
	for _, want := range []string{`"id": 201`, `"id": 212`, "十二使徒遺訓", `"id": 217`} {
		if !strings.Contains(text, want) {
			t.Errorf("list_books missing %q: %q", want, text)
		}
	}
	for _, args := range []string{
		`{}`,
		`{"book":"革利免一書","chapter":1,"query":"敬畏"}`,
		`{"book":"創","chapter":1}`,
		`{"query":"敬畏","from_book":"革利免一書"}`,
	} {
		msg := `{"jsonrpc":"2.0","id":42,"method":"tools/call","params":{"name":"apostolic_fathers","arguments":` + args + `}}`
		responses := runMessages(t, server, msg)
		result, ok := responses[0]["result"].(map[string]any)
		if !ok || result["isError"] != true {
			t.Errorf("args %s: want isError, got %v", args, responses[0])
		}
	}
}

type fakePlacesFetcher struct {
	last fhl.SObjQuery
	err  error
}

func (f *fakePlacesFetcher) FetchPlaces(_ context.Context, q fhl.SObjQuery) (fhl.SObjResponse, error) {
	f.last = q
	if f.err != nil {
		return fhl.SObjResponse{}, f.err
	}
	return fhl.SObjResponse{
		RecordCount: 2,
		Records: []fhl.PlaceRec{
			{ID: 101, EName: "Bethlehem", CName: "伯利恆", ObjPath: "31.705,35.202", IsSite: 1, HasCollect: 1},
			{ID: 103, EName: "bread", CName: "餅", IsSite: 0},
		},
	}, nil
}

func TestServe_ToolsCall_Places(t *testing.T) {
	fake := &fakePlacesFetcher{}
	server := newTestServer(mcp.Dependencies{PlacesFetcher: fake, Timeout: 5 * time.Second})
	// Book as bare number, verse range, sites_only filtering.
	msg := `{"jsonrpc":"2.0","id":41,"method":"tools/call","params":{"name":"places","arguments":{"book":8,"chapter":1,"verse":"1-3","sites_only":true}}}`
	responses := runMessages(t, server, msg)
	result, ok := responses[0]["result"].(map[string]any)
	if !ok || result["isError"] == true {
		t.Fatalf("unexpected result %v", responses[0])
	}
	if fake.last.Book != 8 || fake.last.Chapter != 1 || fake.last.Verse != "1-3" {
		t.Errorf("unexpected query: %+v", fake.last)
	}
	content := result["content"].([]any)
	text := content[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, `"record_count": 1`) || !strings.Contains(text, "伯利恆") ||
		!strings.Contains(text, `"objpath": "31.705,35.202"`) || strings.Contains(text, "餅") {
		t.Errorf("want sites-only JSON with objpath, got: %q", text)
	}

	// Book as name string.
	msg = `{"jsonrpc":"2.0","id":42,"method":"tools/call","params":{"name":"places","arguments":{"book":"Ruth","chapter":1,"verse":"2"}}}`
	responses = runMessages(t, server, msg)
	result, ok = responses[0]["result"].(map[string]any)
	if !ok || result["isError"] == true {
		t.Fatalf("unexpected name-book result %v", responses[0])
	}
	if fake.last.Book != 8 || fake.last.Verse != "2" {
		t.Errorf("name book must resolve to Ruth: %+v", fake.last)
	}

	for _, args := range []string{`{}`, `{"book":67,"chapter":1}`, `{"book":"路得記","chapter":1}`,
		`{"book":8}`, `{"book":8,"chapter":1,"verse":"3-1"}`} {
		msg := `{"jsonrpc":"2.0","id":43,"method":"tools/call","params":{"name":"places","arguments":` + args + `}}`
		responses := runMessages(t, server, msg)
		result, ok := responses[0]["result"].(map[string]any)
		if !ok || result["isError"] != true {
			t.Errorf("args %s: want isError result, got %v", args, responses[0])
		}
	}
}
