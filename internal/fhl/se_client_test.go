package fhl

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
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
