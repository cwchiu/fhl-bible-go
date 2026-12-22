package fhl

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func searchClientForTest(server *httptest.Server) *SearchClient {
	ep, _ := url.Parse(server.URL + "/json/se.php")
	return &SearchClient{
		httpClient:       server.Client(),
		endpoint:         ep,
		maxResponseBytes: maxResponseBytes,
	}
}

const successSEBody = `{"status":"success","orig":"0","key":"愛","record_count":2,"record":[` +
	`{"id":23210,"chineses":"太","engs":"Matt","chap":3,"sec":17,"bible_text":"這是我的愛子，我所喜悅的。"},` +
	`{"id":23211,"chineses":"太","engs":"Matt","chap":3,"sec":18,"bible_text":"測試經文"}]}`

func TestSearchClient_FetchSearch_Success(t *testing.T) {
	var gotQuery url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(successSEBody))
	}))
	defer server.Close()

	got, err := searchClientForTest(server).FetchSearch(
		context.Background(),
		SEQuery{Version: "unv", Query: "愛", Limit: 100},
	)
	if err != nil {
		t.Fatalf("FetchSearch error: %v", err)
	}
	if got.RecordCount != 2 || len(got.Records) != 2 {
		t.Errorf("want 2 records, got count=%d len=%d", got.RecordCount, len(got.Records))
	}
	if got.Records[0].English != "Matt" || got.Records[0].Verse != 17 {
		t.Errorf("unexpected first record: %+v", got.Records[0])
	}
	if got.TotalCount != 2 || got.Offset != 0 || got.Limit != 100 || got.HasMore || got.Truncated {
		t.Errorf("unexpected metadata: %+v", got)
	}
	if gotQuery.Get("q") != "愛" || gotQuery.Get("VERSION") != "unv" || gotQuery.Get("limit") != "100" {
		t.Errorf("unexpected request params: %v", gotQuery)
	}
}

func TestSearchClient_FetchSearch_CountOnly(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"success","orig":"0","key":"愛","record_count":1234}`))
	}))
	defer server.Close()

	got, err := searchClientForTest(server).FetchSearch(
		context.Background(),
		SEQuery{Query: "愛", CountOnly: true},
	)
	if err != nil {
		t.Fatalf("FetchSearch error: %v", err)
	}
	if got.RecordCount != 1234 || len(got.Records) != 0 {
		t.Errorf("want count 1234 and no records, got %+v", got)
	}
	if got.TotalCount != 1234 || got.CountMethod != "distinct_bible_verse" || got.HasMore || got.Truncated {
		t.Errorf("unexpected count-only metadata: %+v", got)
	}
}

func TestSearchClient_FetchSearch_IndexOnly(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`{"status":"success","orig":"0","key":"愛","record_count":1,"record":[{"id":23210,"chineses":"太","engs":"Matt","chap":3,"sec":17}]}`))
	}))
	defer server.Close()

	got, err := searchClientForTest(server).FetchSearch(
		context.Background(),
		SEQuery{Query: "愛", IndexOnly: true},
	)
	if err != nil {
		t.Fatalf("FetchSearch error: %v", err)
	}
	if len(got.Records) != 1 || got.Records[0].BibleText != "" {
		t.Errorf("unexpected records: %+v", got.Records)
	}
}

func TestSearchClient_FetchSearch_Errors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   error
	}{
		{"http error", http.StatusForbidden, `{}`, ErrUnexpectedStatus},
		{"invalid json", http.StatusOK, `not json`, ErrInvalidJSON},
		{"api status", http.StatusOK, `{"status":"error","record_count":0}`, ErrAPIStatus},
		{"count mismatch", http.StatusOK, `{"status":"success","orig":"0","record_count":5,"record":[]}`, ErrInvalidSEResponse},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				w.Write([]byte(tt.body))
			}))
			defer server.Close()

			_, err := searchClientForTest(server).FetchSearch(context.Background(), SEQuery{Query: "愛"})
			if !errors.Is(err, tt.want) {
				t.Errorf("want %v, got: %v", tt.want, err)
			}
		})
	}
}

func TestSearchClient_FetchSearch_InvalidQuery(t *testing.T) {
	_, err := NewSearchClient(nil).FetchSearch(context.Background(), SEQuery{})
	if !errors.Is(err, ErrInvalidSearchQuery) {
		t.Errorf("want ErrInvalidSearchQuery, got: %v", err)
	}
}

func TestSearchClient_FetchSearch_CountOnlyOverflow(t *testing.T) {
	var gotQuery url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"Fail: record count > 500","record_count":4007,"orig":"0","key":"神"}`))
	}))
	defer server.Close()

	got, err := searchClientForTest(server).FetchSearch(
		context.Background(),
		SEQuery{Version: "unv", Query: "神", CountOnly: true, Limit: 100, Offset: 5},
	)
	if err != nil {
		t.Fatalf("FetchSearch error: %v", err)
	}
	if got.TotalCount != 4007 || got.CountMethod != "distinct_bible_verse" || got.Truncated {
		t.Errorf("unexpected overflow metadata: %+v", got)
	}
	if got.RecordCount != 4007 || got.Status != "success" {
		t.Errorf("want total 4007 success, got %+v", got)
	}
	if gotQuery.Has("limit") || gotQuery.Has("offset") {
		t.Errorf("count-only must not send limit/offset: %v", gotQuery)
	}
}

func TestSearchClient_FetchSearch_LimitZeroPaginatesAndDedupes(t *testing.T) {
	page := func(start, n int) string {
		body := `{"status":"success","orig":"0","key":"神","record_count":` +
			itoa(n) + `,"record":[`
		for i := 0; i < n; i++ {
			if i > 0 {
				body += ","
			}
			id := start + i
			body += `{"id":` + itoa(id) + `,"chineses":"創","engs":"Gen","chap":1,"sec":` +
				itoa(id) + `,"bible_text":"經文"}`
		}
		return body + `]}`
	}
	var offsets []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("count_only") == "1" {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"status":"success","orig":"0","key":"神","record_count":502}`))
			return
		}
		offsets = append(offsets, r.URL.Query().Get("offset"))
		if r.URL.Query().Get("limit") != "500" {
			t.Errorf("want page limit 500, got %v", r.URL.Query())
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("offset") {
		case "", "0":
			w.Write([]byte(page(1, 500)))
		case "500":
			// Overlap id 500 to verify dedupe, then a short page ends paging.
			w.Write([]byte(page(500, 3)))
		default:
			t.Errorf("unexpected offset %q", r.URL.Query().Get("offset"))
			w.Write([]byte(page(1, 0)))
		}
	}))
	defer server.Close()

	got, err := searchClientForTest(server).FetchSearch(
		context.Background(), SEQuery{Query: "神", Limit: 0})
	if err != nil {
		t.Fatalf("FetchSearch error: %v", err)
	}
	if got.RecordCount != 502 || len(got.Records) != 502 {
		t.Errorf("want 502 deduped records, got count=%d len=%d", got.RecordCount, len(got.Records))
	}
	if len(offsets) != 2 {
		t.Errorf("want 2 pages, got offsets %v", offsets)
	}
	if got.TotalCount != 502 || got.Limit != 0 || got.HasMore || got.Truncated {
		t.Errorf("unexpected limit=0 metadata: %+v", got)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := ""
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	return digits
}

func TestSearchClient_FetchSearch_RateLimited(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()

	_, err := searchClientForTest(server).FetchSearch(
		context.Background(), SEQuery{Query: "神", CountOnly: true})
	if err == nil {
		t.Fatal("want 429 error, got nil")
	}
	for _, want := range []string{"429", "Too Many Requests", "retry after 30s"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q missing %q", err, want)
		}
	}
}

func TestSearchClient_FetchSearch_BoundedPageMetadata(t *testing.T) {
	page := func(start, n int) string {
		body := `{"status":"success","orig":"0","key":"神","record_count":` + itoa(n) + `,"record":[`
		for i := 0; i < n; i++ {
			if i > 0 {
				body += ","
			}
			id := start + i
			body += `{"id":` + itoa(id) + `,"chineses":"創","engs":"Gen","chap":1,"sec":` +
				itoa(id) + `,"bible_text":"經文"}`
		}
		return body + `]}`
	}
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("count_only") == "1" {
			w.Write([]byte(`{"status":"Fail: record count > 500","record_count":4007,"orig":"0","key":"神"}`))
			return
		}
		switch r.URL.Query().Get("offset") {
		case "", "0":
			w.Write([]byte(page(1, 500)))
		case "4000":
			w.Write([]byte(page(4001, 7)))
		default:
			t.Errorf("unexpected offset %q", r.URL.Query().Get("offset"))
			w.Write([]byte(page(1, 0)))
		}
	}))
	defer server.Close()

	client := searchClientForTest(server)
	got, err := client.FetchSearch(context.Background(),
		SEQuery{Version: "unv", Query: "神", Limit: 500, Offset: 0})
	if err != nil {
		t.Fatalf("FetchSearch error: %v", err)
	}
	if got.TotalCount != 4007 || got.Offset != 0 || got.Limit != 500 || !got.HasMore || !got.Truncated {
		t.Errorf("unexpected first-page metadata: %+v", got)
	}
	if requests != 2 {
		t.Errorf("full page should cost one extra count request, got %d requests", requests)
	}

	got, err = client.FetchSearch(context.Background(),
		SEQuery{Version: "unv", Query: "神", Limit: 500, Offset: 4000})
	if err != nil {
		t.Fatalf("FetchSearch error: %v", err)
	}
	if got.TotalCount != 4007 || got.Offset != 4000 || got.HasMore || got.Truncated {
		t.Errorf("unexpected last-page metadata: %+v", got)
	}
	if requests != 3 {
		t.Errorf("short last page should not need a count request, got %d requests", requests)
	}
}
