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

func apocryphaClientForTest(server *httptest.Server) *ApocryphaClient {
	qsub, _ := url.Parse(server.URL + "/json/qsub.php")
	sesub, _ := url.Parse(server.URL + "/json/sesub.php")
	return &ApocryphaClient{
		httpClient:       server.Client(),
		qsubEndpoint:     qsub,
		sesubEndpoint:    sesub,
		maxResponseBytes: maxResponseBytes,
	}
}

func TestApocryphaClient_ReadSuccess(t *testing.T) {
	var gotPath string
	var gotQuery url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"success","record_count":1,"v_name":"次經","version":"c1933","proc":1,` +
			`"record":[{"engs":"1Mc","chineses":"馬一","chap":1,"sec":1,"bible_text":"亞歷山大之後"}]}`))
	}))
	defer server.Close()

	got, err := apocryphaClientForTest(server).FetchApocrypha(
		context.Background(),
		QSubQuery{BookID: 101, Chapter: 1, Verse: "1", Version: "c1933"},
	)
	if err != nil {
		t.Fatalf("FetchApocrypha error: %v", err)
	}
	if got.RecordCount != 1 || got.Records[0].Chinese != "馬一" || got.Records[0].BibleText != "亞歷山大之後" {
		t.Errorf("unexpected response: %+v", got)
	}
	if gotPath != "/json/qsub.php" || gotQuery.Get("chineses") != "馬一" ||
		gotQuery.Get("chap") != "1" || gotQuery.Get("sec") != "1" ||
		gotQuery.Has("bid") || gotQuery.Has("gb") {
		t.Errorf("unexpected request: %s?%v", gotPath, gotQuery)
	}
}

func TestApocryphaClient_ReadCHDCStripsHTML(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"success","record_count":1,"v_name":"chdc","version":"chdc","proc":1,` +
			`"record":[{"engs":"1Mc","chineses":"馬一","chap":1,"sec":1,"bible_text":"<p><u>敬畏</u>耶和華</p>"}]}`))
	}))
	defer server.Close()

	got, err := apocryphaClientForTest(server).FetchApocrypha(
		context.Background(),
		QSubQuery{BookID: 101, Chapter: 1, Verse: "1", Version: "chdc"},
	)
	if err != nil {
		t.Fatalf("FetchApocrypha error: %v", err)
	}
	if got.Records[0].BibleText != "敬畏耶和華" {
		t.Errorf("chdc HTML must be stripped, got %q", got.Records[0].BibleText)
	}
}

func TestApocryphaClient_SearchRangeAndSimplified(t *testing.T) {
	var gotPath string
	var gotQuery url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"success","record_count":1,` +
			`"record":[{"id":31001,"chineses":"马一","engs":"1Mc","chap":1,"sec":1,"bible_text":"敬畏"}]}`))
	}))
	defer server.Close()

	got, err := apocryphaClientForTest(server).FetchApocryphaSearch(
		context.Background(),
		SESubQuery{Version: "c1933", Query: "敬畏", RangeFrom: 101, RangeTo: 103, Limit: 2, Simplified: true},
	)
	if err != nil {
		t.Fatalf("FetchApocryphaSearch error: %v", err)
	}
	if got.RecordCount != 1 || got.Records[0].English != "1Mc" {
		t.Errorf("unexpected response: %+v", got)
	}
	if gotPath != "/json/sesub.php" || gotQuery.Get("q") != "敬畏" ||
		gotQuery.Get("VERSION") != "c1933" || gotQuery.Get("RANGE") != "3" ||
		gotQuery.Get("range_bid") != "101" || gotQuery.Get("range_eid") != "103" ||
		gotQuery.Get("limit") != "2" || gotQuery.Get("gb") != "1" {
		t.Errorf("unexpected request: %s?%v", gotPath, gotQuery)
	}
}

func TestApocryphaClient_SearchCountAndIndexOnly(t *testing.T) {
	tests := []struct {
		name  string
		body  string
		query SESubQuery
	}{
		{"count only", `{"status":"success","record_count":7}`,
			SESubQuery{Query: "敬畏", CountOnly: true}},
		{"index only", `{"status":"success","record_count":1,"record":[{"id":1,"chineses":"馬一","engs":"1Mc","chap":1,"sec":1}]}`,
			SESubQuery{Query: "敬畏", IndexOnly: true}},
		{"chdc strips html", `{"status":"success","record_count":1,"record":[{"id":1,"chineses":"馬一","engs":"1Mc","chap":1,"sec":1,"bible_text":"<p>敬畏</p>"}]}`,
			SESubQuery{Query: "敬畏", Version: "chdc"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(tt.body))
			}))
			defer server.Close()

			got, err := apocryphaClientForTest(server).FetchApocryphaSearch(context.Background(), tt.query)
			if err != nil {
				t.Fatalf("FetchApocryphaSearch error: %v", err)
			}
			if tt.query.Version == "chdc" && strings.Contains(got.Records[0].BibleText, "<") {
				t.Errorf("chdc HTML must be stripped, got %q", got.Records[0].BibleText)
			}
		})
	}
}

func TestApocryphaClient_InvalidQuery(t *testing.T) {
	client := NewApocryphaClient(nil)
	if _, err := client.FetchApocrypha(context.Background(), QSubQuery{}); !errors.Is(err, ErrInvalidApocryphaQuery) {
		t.Errorf("want ErrInvalidApocryphaQuery, got %v", err)
	}
	if _, err := client.FetchApocryphaSearch(context.Background(), SESubQuery{}); !errors.Is(err, ErrInvalidApocryphaQuery) {
		t.Errorf("want ErrInvalidApocryphaQuery, got %v", err)
	}
}
