package fhl

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func commentaryClientForTest(server *httptest.Server) *CommentaryClient {
	ep, _ := url.Parse(server.URL + "/json/sc.php")
	return &CommentaryClient{
		httpClient:       server.Client(),
		endpoint:         ep,
		maxResponseBytes: maxResponseBytes,
	}
}

func successSCBody(t *testing.T) []byte {
	t.Helper()
	resp := SCResponse{
		Status:      "success",
		RecordCount: 1,
		Records: []CommentaryRec{
			{
				Title:    "創世記 1章9節 到 1章13節",
				BookName: "信望愛站註釋",
				ComText:  "commentary text",
			},
		},
	}
	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal test body: %v", err)
	}
	return b
}

func TestCommentaryClient_FetchCommentary_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(successSCBody(t))
	}))
	defer server.Close()

	got, err := commentaryClientForTest(server).FetchCommentary(context.Background(), SCQuery{Book: 1, Chapter: 1, Verse: 10})
	if err != nil {
		t.Fatalf("FetchCommentary error: %v", err)
	}
	if got.RecordCount != 1 || len(got.Records) != 1 {
		t.Errorf("want 1 record, got %d", len(got.Records))
	}
	if got.Records[0].Title != "創世記 1章9節 到 1章13節" {
		t.Errorf("title = %q, unexpected", got.Records[0].Title)
	}
}

func TestCommentaryClient_FetchCommentary_EmptyRecords(t *testing.T) {
	resp := SCResponse{Status: "success", RecordCount: 0, Records: []CommentaryRec{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		b, _ := json.Marshal(resp)
		w.Write(b)
	}))
	defer server.Close()

	got, err := commentaryClientForTest(server).FetchCommentary(context.Background(), SCQuery{Book: 1, Chapter: 1, Verse: 0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got.Records) != 0 {
		t.Errorf("want 0 records, got %d", len(got.Records))
	}
}

func TestCommentaryClient_FetchCommentary_NonJSONContentType_ValidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write(successSCBody(t))
	}))
	defer server.Close()

	_, err := commentaryClientForTest(server).FetchCommentary(context.Background(), SCQuery{Book: 1, Chapter: 1, Verse: 10})
	if err != nil {
		t.Errorf("want success for text/html with valid JSON body, got: %v", err)
	}
}

func TestCommentaryClient_FetchCommentary_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	_, err := commentaryClientForTest(server).FetchCommentary(context.Background(), SCQuery{Book: 1, Chapter: 1, Verse: 1})
	if err == nil {
		t.Error("want error for 500 status")
	}
}

func TestCommentaryClient_FetchCommentary_MalformedJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`not json`))
	}))
	defer server.Close()

	_, err := commentaryClientForTest(server).FetchCommentary(context.Background(), SCQuery{Book: 1, Chapter: 1, Verse: 1})
	if err == nil {
		t.Error("want error for malformed JSON")
	}
}

func TestCommentaryClient_FetchCommentary_InvalidQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer server.Close()

	_, err := commentaryClientForTest(server).FetchCommentary(context.Background(), SCQuery{Book: 0, Chapter: 1})
	if err == nil {
		t.Error("want error for invalid query")
	}
}

func TestCommentaryClient_FetchCommentarySources(t *testing.T) {
	var gotQuery url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"success","record_count":2,"record":[{"id":3,"name":"信望愛站註釋"},{"id":4,"name":"串珠"}]}`))
	}))
	defer server.Close()

	got, err := commentaryClientForTest(server).FetchCommentarySources(context.Background(), false)
	if err != nil {
		t.Fatalf("FetchCommentarySources: %v", err)
	}
	if gotQuery.Get("validbook") != "1" {
		t.Errorf("validbook param missing: %v", gotQuery)
	}
	if len(got.Records) != 2 || got.Records[1].ID != 4 || got.Records[1].Name != "串珠" {
		t.Errorf("unexpected sources %+v", got.Records)
	}
}
