package fhl

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func referenceClientForTest(server *httptest.Server) *ReferenceClient {
	ep, _ := url.Parse(server.URL + "/json/qsb.php")
	return &ReferenceClient{
		httpClient:       server.Client(),
		endpoint:         ep,
		maxResponseBytes: maxResponseBytes,
	}
}

func TestReferenceClient_SuccessAndEmpty(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"one verse", `{"status":"success","record_count":1,"proc":0,"record":[{"chineses":"約","engs":"John","chap":3,"sec":16,"bible_text":"神愛世人"}]}`, 1},
		{"not found", `{"status":"success","record_count":0,"proc":0,"record":[]}`, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotQuery url.Values
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotQuery = r.URL.Query()
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(tt.body))
			}))
			defer server.Close()
			got, err := referenceClientForTest(server).FetchReference(
				context.Background(), QSBQuery{Ref: "約 3:16", Version: "unv"})
			if err != nil {
				t.Fatalf("FetchReference error: %v", err)
			}
			if got.RecordCount != tt.want {
				t.Errorf("want %d records, got %d", tt.want, got.RecordCount)
			}
			if gotQuery.Get("qstr") != "約 3:16" || gotQuery.Get("version") != "unv" {
				t.Errorf("unexpected request params: %v", gotQuery)
			}
		})
	}
}

func TestReferenceClient_TruncatedJSON(t *testing.T) {
	// qsb.php returns truncated JSON for unparseable reference strings.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("{\n"))
	}))
	defer server.Close()
	_, err := referenceClientForTest(server).FetchReference(
		context.Background(), QSBQuery{Ref: "zzz", Version: "unv"})
	if !errors.Is(err, ErrInvalidQSBResponse) {
		t.Errorf("want ErrInvalidQSBResponse for truncated JSON, got %v", err)
	}
}
