// Package scenario is the CLI/MCP behavior-consistency harness (issue #61).
//
// Each scenario pack under this directory is the single source of truth:
// scenario.json declares steps (CLI argv + MCP tool call) and expectations,
// fixtures/*.json are sanitized upstream stub responses. The runner executes
// every step through both entry points against an in-process stub transport
// (CI never calls the real upstream), then canonical-compares the two
// results. Intentional asymmetries must be registered in allow_diff with a
// path, a reason, and an issue number; validation rejects entries without
// a reason.
package scenario

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/cwchiu/fhl-bible-go/internal/app"
	"github.com/cwchiu/fhl-bible-go/internal/fhl"
	"github.com/cwchiu/fhl-bible-go/internal/mcp"
)

type allowDiff struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
	Issue  int    `json:"issue"`
}

type assertion struct {
	Path  string `json:"path"`
	Op    string `json:"op"`
	Value any    `json:"value,omitempty"`
}

type expect struct {
	UpstreamCalls     int         `json:"upstream_calls"`
	UpstreamEndpoints []string    `json:"upstream_endpoints"`
	Assertions        []assertion `json:"assertions,omitempty"`
	TextContains      []string    `json:"text_contains,omitempty"`
	ErrorContains     []string    `json:"error_contains,omitempty"`
	AllowDiff         []allowDiff `json:"allow_diff,omitempty"`
}

type step struct {
	Name    string   `json:"name"`
	Compare string   `json:"compare"` // json | text | error
	CLI     []string `json:"cli"`
	MCP     struct {
		Tool      string         `json:"tool"`
		Arguments map[string]any `json:"arguments"`
	} `json:"mcp"`
	Fixtures []string `json:"fixtures,omitempty"`
	Expect   expect   `json:"expect"`
}

type scenario struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Steps []step `json:"steps"`
	dir   string
}

type fixture struct {
	Endpoint    string            `json:"endpoint"`
	Captured    string            `json:"captured"`
	Params      map[string]string `json:"params,omitempty"`
	Status      int               `json:"status"`
	ContentType string            `json:"content_type"`
	Body        json.RawMessage   `json:"body,omitempty"`
	BodyText    *string           `json:"body_text,omitempty"`
}

// validateScenario enforces pack discipline: allow_diff entries need a
// path, a non-empty reason, and an issue number (issue #61 decision 3).
func validateScenario(sc scenario) error {
	if sc.ID == "" || len(sc.Steps) == 0 {
		return fmt.Errorf("scenario %q: id and at least one step are required", sc.ID)
	}
	for _, st := range sc.Steps {
		switch st.Compare {
		case "json", "text", "error":
		default:
			return fmt.Errorf("%s/%s: compare must be json, text, or error", sc.ID, st.Name)
		}
		for _, ad := range st.Expect.AllowDiff {
			if ad.Path == "" || strings.TrimSpace(ad.Reason) == "" || ad.Issue <= 0 {
				return fmt.Errorf("%s/%s: allow_diff %q needs path, reason, and issue number", sc.ID, st.Name, ad.Path)
			}
		}
		for _, a := range st.Expect.Assertions {
			switch a.Op {
			case "eq", "contains", "exists", "absent", "gte", "lte", "len_eq":
			default:
				return fmt.Errorf("%s/%s: unknown assertion op %q", sc.ID, st.Name, a.Op)
			}
		}
	}
	return nil
}

var uuidPattern = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)

func loadScenarios(t *testing.T) []scenario {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var out []scenario
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(e.Name(), "scenario.json"))
		if err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		var sc scenario
		if err := json.Unmarshal(raw, &sc); err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		sc.dir = e.Name()
		if !strings.HasPrefix(e.Name(), sc.ID+"-") {
			t.Fatalf("%s: directory must start with scenario id %s-", e.Name(), sc.ID)
		}
		if err := validateScenario(sc); err != nil {
			t.Fatal(err)
		}
		out = append(out, sc)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	if len(out) == 0 {
		t.Fatal("no scenario packs found")
	}
	return out
}

func loadFixtures(t *testing.T, sc scenario, st step) []fixture {
	t.Helper()
	var out []fixture
	for _, rel := range st.Fixtures {
		raw, err := os.ReadFile(filepath.Join(sc.dir, rel))
		if err != nil {
			t.Fatalf("%s/%s: %v", sc.ID, st.Name, err)
		}
		if uuidPattern.Match(raw) || bytes.Contains(bytes.ToLower(raw), []byte("token")) {
			t.Fatalf("%s/%s: fixture %s must not contain token/UUID", sc.ID, st.Name, rel)
		}
		var fx fixture
		if err := json.Unmarshal(raw, &fx); err != nil {
			t.Fatalf("%s/%s fixture %s: %v", sc.ID, st.Name, rel, err)
		}
		if fx.Endpoint == "" || fx.Captured == "" {
			t.Fatalf("%s/%s fixture %s: endpoint and captured date are required", sc.ID, st.Name, rel)
		}
		out = append(out, fx)
	}
	return out
}

// stubTransport answers upstream requests from fixtures and records a ledger.
type stubTransport struct {
	fixtures  []fixture
	ledger    []string
	unmatched []string
}

func (s *stubTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	s.ledger = append(s.ledger, req.URL.Path)
	q := req.URL.Query()
	for _, fx := range s.fixtures {
		if fx.Endpoint != req.URL.Path {
			continue
		}
		match := true
		for k, v := range fx.Params {
			if q.Get(k) != v {
				match = false
				break
			}
		}
		if !match {
			continue
		}
		body := fx.Body
		if fx.BodyText != nil {
			body = []byte(*fx.BodyText)
		}
		status := fx.Status
		if status == 0 {
			status = http.StatusOK
		}
		ct := fx.ContentType
		if ct == "" {
			ct = "application/json"
		}
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{ct}},
			Body:       io.NopCloser(bytes.NewReader(body)),
			Request:    req,
		}, nil
	}
	s.unmatched = append(s.unmatched, req.URL.String())
	return &http.Response{
		StatusCode: http.StatusNotFound,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"status":"no fixture"}`)),
		Request:    req,
	}, nil
}

func depsFor(stub *stubTransport) (app.Dependencies, mcp.Dependencies) {
	hc := &http.Client{Transport: stub}
	shared := struct {
		fetcher     *fhl.Client
		commentary  *fhl.CommentaryClient
		words       *fhl.WordAnalysisClient
		search      *fhl.SearchClient
		dict        *fhl.DictClient
		dictKeyword *fhl.DictKeywordClient
		dictTop     *fhl.DictTopClient
		commentaryS *fhl.CommentarySearchClient
		topic       *fhl.TopicClient
		reference   *fhl.ReferenceClient
		apocrypha   *fhl.ApocryphaClient
		af          *fhl.ApostolicFathersClient
		places      *fhl.PlacesClient
	}{
		fhl.NewClient(hc), fhl.NewCommentaryClient(hc), fhl.NewWordAnalysisClient(hc),
		fhl.NewSearchClient(hc), fhl.NewDictClient(hc), fhl.NewDictKeywordClient(hc),
		fhl.NewDictTopClient(hc), fhl.NewCommentarySearchClient(hc), fhl.NewTopicClient(hc),
		fhl.NewReferenceClient(hc), fhl.NewApocryphaClient(hc),
		fhl.NewApostolicFathersClient(hc), fhl.NewPlacesClient(hc),
	}
	appDeps := app.Dependencies{
		Fetcher: shared.fetcher, CommentaryFetcher: shared.commentary,
		WordAnalysisFetcher: shared.words, SearchFetcher: shared.search,
		DictFetcher: shared.dict, DictKeywordFetcher: shared.dictKeyword,
		DictTopFetcher: shared.dictTop, CommentarySearchFetcher: shared.commentaryS,
		TopicFetcher: shared.topic, ReferenceFetcher: shared.reference,
		ApocryphaFetcher: shared.apocrypha, ApostolicFathersFetcher: shared.af,
		PlacesFetcher: shared.places,
	}
	mcpDeps := mcp.Dependencies{
		Fetcher: shared.fetcher, CommentaryFetcher: shared.commentary,
		WordAnalysisFetcher: shared.words, SearchFetcher: shared.search,
		DictFetcher: shared.dict, DictKeywordFetcher: shared.dictKeyword,
		DictTopFetcher: shared.dictTop, CommentarySearchFetcher: shared.commentaryS,
		TopicFetcher: shared.topic, ReferenceFetcher: shared.reference,
		ApocryphaFetcher: shared.apocrypha, ApostolicFathersFetcher: shared.af,
		PlacesFetcher: shared.places, Timeout: 5 * time.Second,
	}
	return appDeps, mcpDeps
}

type entryResult struct {
	text      string
	isError   bool
	ledger    []string
	unmatched []string
}

func runCLI(st step, fixtures []fixture) entryResult {
	stub := &stubTransport{fixtures: fixtures}
	appDeps, _ := depsFor(stub)
	var stdout, stderr bytes.Buffer
	code := app.Run(context.Background(), st.CLI, &stdout, &stderr, appDeps)
	text := stdout.String()
	if code != 0 {
		text = stderr.String()
	}
	return entryResult{text: text, isError: code != 0, ledger: stub.ledger, unmatched: stub.unmatched}
}

func runMCP(t *testing.T, st step, fixtures []fixture) entryResult {
	t.Helper()
	stub := &stubTransport{fixtures: fixtures}
	_, mcpDeps := depsFor(stub)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := mcp.NewServer(mcpDeps, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(server.NewStreamableHTTPHandler(ctx))
	defer ts.Close()

	args, _ := json.Marshal(st.MCP.Arguments)
	payload := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":%q,"arguments":%s}}`, st.MCP.Tool, args)
	resp, err := http.Post(ts.URL+"/mcp", "application/json", strings.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var rpc struct {
		Result struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
		Error any `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rpc); err != nil {
		t.Fatal(err)
	}
	if rpc.Error != nil {
		t.Fatalf("MCP rpc error: %v", rpc.Error)
	}
	var sb strings.Builder
	for _, c := range rpc.Result.Content {
		sb.WriteString(c.Text)
	}
	return entryResult{text: sb.String(), isError: rpc.Result.IsError, ledger: stub.ledger, unmatched: stub.unmatched}
}

// diffJSON returns canonical diff paths between two decoded JSON values.
func diffJSON(path string, a, b any, allow []allowDiff, out *[]string) {
	for _, ad := range allow {
		if path == ad.Path || strings.HasPrefix(path, ad.Path+".") || strings.HasPrefix(path, ad.Path+"[") {
			return
		}
	}
	if reflect.DeepEqual(a, b) {
		return
	}
	am, aok := a.(map[string]any)
	bm, bok := b.(map[string]any)
	if aok && bok {
		keys := map[string]bool{}
		for k := range am {
			keys[k] = true
		}
		for k := range bm {
			keys[k] = true
		}
		sorted := make([]string, 0, len(keys))
		for k := range keys {
			sorted = append(sorted, k)
		}
		sort.Strings(sorted)
		for _, k := range sorted {
			diffJSON(path+"."+k, am[k], bm[k], allow, out)
		}
		return
	}
	as, aok := a.([]any)
	bs, bok := b.([]any)
	if aok && bok && len(as) == len(bs) {
		for i := range as {
			diffJSON(fmt.Sprintf("%s[%d]", path, i), as[i], bs[i], allow, out)
		}
		return
	}
	*out = append(*out, fmt.Sprintf("%s: cli=%v mcp=%v", path, a, b))
}

func lookupPath(root any, path string) (any, bool) {
	if !strings.HasPrefix(path, "$") {
		return nil, false
	}
	cur := root
	rest := strings.TrimPrefix(path, "$")
	for rest != "" {
		switch {
		case strings.HasPrefix(rest, "."):
			rest = rest[1:]
			end := strings.IndexAny(rest, ".[")
			key := rest
			if end >= 0 {
				key = rest[:end]
			}
			m, ok := cur.(map[string]any)
			if !ok {
				return nil, false
			}
			cur, ok = m[key]
			if !ok {
				return nil, false
			}
			rest = rest[len(key):]
		case strings.HasPrefix(rest, "["):
			end := strings.Index(rest, "]")
			if end < 0 {
				return nil, false
			}
			idx, err := strconv.Atoi(rest[1:end])
			if err != nil {
				return nil, false
			}
			s, ok := cur.([]any)
			if !ok || idx < 0 || idx >= len(s) {
				return nil, false
			}
			cur = s[idx]
			rest = rest[end+1:]
		default:
			return nil, false
		}
	}
	return cur, true
}

func checkAssertions(t *testing.T, sc scenario, st step, entry string, root any) {
	t.Helper()
	for _, a := range st.Expect.Assertions {
		got, ok := lookupPath(root, a.Path)
		fail := func(msg string) {
			t.Errorf("%s/%s %s assertion %s %s: %s (got %v)", sc.ID, st.Name, entry, a.Path, a.Op, msg, got)
		}
		switch a.Op {
		case "exists":
			if !ok {
				fail("path absent")
			}
		case "absent":
			if ok {
				fail("path present")
			}
		case "eq":
			if !ok || !reflect.DeepEqual(got, a.Value) {
				fail(fmt.Sprintf("want %v", a.Value))
			}
		case "contains":
			s, isStr := got.(string)
			want, _ := a.Value.(string)
			if !ok || !isStr || !strings.Contains(s, want) {
				fail(fmt.Sprintf("want containing %q", want))
			}
		case "gte", "lte":
			g, gok := got.(float64)
			w, wok := a.Value.(float64)
			if !ok || !gok || !wok || (a.Op == "gte" && g < w) || (a.Op == "lte" && g > w) {
				fail(fmt.Sprintf("want %s %v", a.Op, a.Value))
			}
		case "len_eq":
			s, isSlice := got.([]any)
			w, _ := a.Value.(float64)
			if !ok || !isSlice || float64(len(s)) != w {
				fail(fmt.Sprintf("want len %v", a.Value))
			}
		}
	}
}

func TestScenarios(t *testing.T) {
	for _, sc := range loadScenarios(t) {
		sc := sc
		t.Run(sc.ID+" "+sc.Title, func(t *testing.T) {
			t.Parallel()
			for _, st := range sc.Steps {
				fixtures := loadFixtures(t, sc, st)
				cli := runCLI(st, fixtures)
				mcpr := runMCP(t, st, fixtures)
				repro := fmt.Sprintf("go test ./tests/scenario/ -run 'TestScenarios/%s' -v", sc.ID)

				for entry, res := range map[string]entryResult{"cli": cli, "mcp": mcpr} {
					if len(res.unmatched) > 0 {
						t.Errorf("%s/%s %s: unmatched upstream requests %v (repro: %s)", sc.ID, st.Name, entry, res.unmatched, repro)
					}
					if len(res.ledger) != st.Expect.UpstreamCalls {
						t.Errorf("%s/%s %s: upstream_calls=%d want %d ledger=%v (repro: %s)", sc.ID, st.Name, entry, len(res.ledger), st.Expect.UpstreamCalls, res.ledger, repro)
					}
					if !reflect.DeepEqual(nonNil(res.ledger), nonNil(st.Expect.UpstreamEndpoints)) {
						t.Errorf("%s/%s %s: upstream endpoints=%v want %v", sc.ID, st.Name, entry, res.ledger, st.Expect.UpstreamEndpoints)
					}
				}
				if !reflect.DeepEqual(nonNil(cli.ledger), nonNil(mcpr.ledger)) {
					t.Errorf("%s/%s: upstream ledger differs cli=%v mcp=%v", sc.ID, st.Name, cli.ledger, mcpr.ledger)
				}

				switch st.Compare {
				case "json":
					if cli.isError || mcpr.isError {
						t.Fatalf("%s/%s: unexpected error cli=%q mcp=%q", sc.ID, st.Name, cli.text, mcpr.text)
					}
					var cliJSON, mcpJSON any
					if err := json.Unmarshal([]byte(cli.text), &cliJSON); err != nil {
						t.Fatalf("%s/%s cli not JSON: %v %q", sc.ID, st.Name, err, cli.text)
					}
					if err := json.Unmarshal([]byte(mcpr.text), &mcpJSON); err != nil {
						t.Fatalf("%s/%s mcp not JSON: %v %q", sc.ID, st.Name, err, mcpr.text)
					}
					var diffs []string
					diffJSON("$", cliJSON, mcpJSON, st.Expect.AllowDiff, &diffs)
					for _, d := range diffs {
						t.Errorf("%s/%s diff %s (repro: %s)", sc.ID, st.Name, d, repro)
					}
					checkAssertions(t, sc, st, "cli", cliJSON)
					checkAssertions(t, sc, st, "mcp", mcpJSON)
				case "text":
					if cli.isError || mcpr.isError {
						t.Fatalf("%s/%s: unexpected error cli=%q mcp=%q", sc.ID, st.Name, cli.text, mcpr.text)
					}
					if strings.TrimRight(cli.text, "\n") != strings.TrimRight(mcpr.text, "\n") {
						t.Errorf("%s/%s text diff:\ncli=%q\nmcp=%q (repro: %s)", sc.ID, st.Name, cli.text, mcpr.text, repro)
					}
					for _, want := range st.Expect.TextContains {
						if !strings.Contains(cli.text, want) || !strings.Contains(mcpr.text, want) {
							t.Errorf("%s/%s: both entries must contain %q", sc.ID, st.Name, want)
						}
					}
				case "error":
					if !cli.isError || !mcpr.isError {
						t.Fatalf("%s/%s: both entries must error, cli isError=%v %q, mcp isError=%v %q", sc.ID, st.Name, cli.isError, cli.text, mcpr.isError, mcpr.text)
					}
					for _, want := range st.Expect.ErrorContains {
						if !strings.Contains(cli.text, want) || !strings.Contains(mcpr.text, want) {
							t.Errorf("%s/%s: both errors must contain %q\ncli=%q\nmcp=%q (repro: %s)", sc.ID, st.Name, want, cli.text, mcpr.text, repro)
						}
					}
				}
			}
		})
	}
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// TestValidateAllowDiffRequiresReason covers acceptance case 3: an
// allow_diff entry without a reason (or issue) fails validation.
func TestValidateAllowDiffRequiresReason(t *testing.T) {
	base := scenario{ID: "S99", Steps: []step{{Name: "x", Compare: "json"}}}
	if err := validateScenario(base); err != nil {
		t.Fatalf("valid scenario rejected: %v", err)
	}
	for _, ad := range []allowDiff{
		{Path: "$.hint", Issue: 61},
		{Path: "$.hint", Reason: "cli only"},
		{Reason: "cli only", Issue: 61},
	} {
		sc := base
		sc.Steps = []step{{Name: "x", Compare: "json", Expect: expect{AllowDiff: []allowDiff{ad}}}}
		if err := validateScenario(sc); err == nil {
			t.Errorf("allow_diff %+v must fail validation", ad)
		}
	}
}
