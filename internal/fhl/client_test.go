package fhl

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func testQuery() QBQuery {
	return QBQuery{Book: 1, Chapter: 1, Version: "nstrunv"}
}

func successBody(t *testing.T, q QBQuery) []byte {
	t.Helper()
	resp := QBResponse{
		Status:      "success",
		RecordCount: 1,
		Version:     q.Version,
		Records: []Verse{{
			Book: q.Book, English: "Gen", Chinese: "\u5275",
			Chapter: q.Chapter, Verse: 1, BibleText: "\u8d77\u521d\uff0c\u795e\u5275\u9020\u5929\u5730\u3002",
		}},
		Previous: &Reference{Book: q.Book, Chinese: "\u5275", English: "Gen", Chapter: q.Chapter, Verse: 1},
		Next:     &Reference{Book: q.Book, Chinese: "\u5275", English: "Gen", Chapter: q.Chapter, Verse: 2},
	}
	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal test body: %v", err)
	}
	return b
}

func clientForTest(server *httptest.Server) *Client {
	ep, _ := url.Parse(server.URL + "/api/qb.php")
	return &Client{
		httpClient:       server.Client(),
		endpoint:         ep,
		maxResponseBytes: maxResponseBytes,
	}
}

func TestClientFetch_Success(t *testing.T) {
	q := testQuery()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write(successBody(t, q))
	}))
	defer server.Close()

	result, err := clientForTest(server).Fetch(context.Background(), q)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Records) != 1 {
		t.Errorf("want 1 record, got %d", len(result.Records))
	}
}

func TestClientFetch_NonSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	_, err := clientForTest(server).Fetch(context.Background(), testQuery())
	if !errors.Is(err, ErrUnexpectedStatus) {
		t.Fatalf("want ErrUnexpectedStatus, got %v", err)
	}
}

func TestClientFetch_BadContentType_HTMLBody(t *testing.T) {
	// text/html with an HTML body must fail (both content-type and JSON errors reported).
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<html></html>"))
	}))
	defer server.Close()

	_, err := clientForTest(server).Fetch(context.Background(), testQuery())
	if !errors.Is(err, ErrInvalidContentType) {
		t.Fatalf("want ErrInvalidContentType, got %v", err)
	}
	if !errors.Is(err, ErrInvalidJSON) {
		t.Fatalf("want ErrInvalidJSON wrapped in error, got %v", err)
	}
}

func TestClientFetch_BadContentType_JSONBody(t *testing.T) {
	// text/html with a valid JSON body must succeed (FHL ncv behaviour).
	q := testQuery()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write(successBody(t, q))
	}))
	defer server.Close()

	result, err := clientForTest(server).Fetch(context.Background(), q)
	if err != nil {
		t.Fatalf("unexpected error for text/html with valid JSON body: %v", err)
	}
	if len(result.Records) != 1 {
		t.Errorf("want 1 record, got %d", len(result.Records))
	}
}

func TestClientFetch_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("not json"))
	}))
	defer server.Close()

	_, err := clientForTest(server).Fetch(context.Background(), testQuery())
	if !errors.Is(err, ErrInvalidJSON) {
		t.Fatalf("want ErrInvalidJSON, got %v", err)
	}
}

func TestClientFetch_TrailingJSON(t *testing.T) {
	q := testQuery()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(successBody(t, q))
		w.Write([]byte(`{}`))
	}))
	defer server.Close()

	_, err := clientForTest(server).Fetch(context.Background(), q)
	if !errors.Is(err, ErrInvalidJSON) {
		t.Fatalf("want ErrInvalidJSON, got %v", err)
	}
}

func TestClientFetch_ResponseTooLarge(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(strings.Repeat("a", 5<<20)))
	}))
	defer server.Close()

	_, err := clientForTest(server).Fetch(context.Background(), testQuery())
	if !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("want ErrResponseTooLarge, got %v", err)
	}
}

func TestClientFetch_ContextCancel(t *testing.T) {
	ready := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(ready)
		<-r.Context().Done()
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-ready
		cancel()
	}()

	_, err := clientForTest(server).Fetch(ctx, testQuery())
	if err == nil {
		t.Fatal("want error for cancelled context, got nil")
	}
}
