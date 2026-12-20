package fhl

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func commentarySearchClientForTest(server *httptest.Server) *CommentarySearchClient {
	ep, _ := url.Parse(server.URL + "/json/ssc.php")
	return &CommentarySearchClient{
		httpClient:       server.Client(),
		endpoint:         ep,
		maxResponseBytes: maxResponseBytes,
	}
}

const successSSCBody = `{"status":"success","record_count":2,"record":[` +
	`{"title":"馬可福音 1章29節 到 1章31節","tag":3,"book_name":"信望愛站註釋",` +
	`"chinesef":"馬可福音                                    ","engs":"Mark","bchap":1,"bsec":29,"echap":1,"esec":31},` +
	`{"title":"馬可福音 2章13節 到 2章17節","tag":3,"book_name":"信望愛站註釋",` +
	`"chinesef":"馬可福音                                    ","engs":"Mark","bchap":2,"bsec":13,"echap":2,"esec":17}]}`

func TestCommentarySearchClient_Success(t *testing.T) {
	var gotQuery url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(successSSCBody))
	}))
	defer server.Close()

	got, err := commentarySearchClientForTest(server).FetchCommentarySearch(
		context.Background(),
		SSCQuery{Sources: []int{3}, Query: "恩典"},
	)
	if err != nil {
		t.Fatalf("FetchCommentarySearch error: %v", err)
	}
	if got.RecordCount != 2 || len(got.Records) != 2 {
		t.Errorf("want 2 records, got count=%d len=%d", got.RecordCount, len(got.Records))
	}
	if got.Records[0].ChineseF != "馬可福音" {
		t.Errorf("chinesef must be trimmed, got %q", got.Records[0].ChineseF)
	}
	if got.Records[0].Engs != "Mark" || got.Records[0].BeginVerse != 29 || got.Records[0].Tag != 3 {
		t.Errorf("unexpected first record: %+v", got.Records[0])
	}
	if gotQuery.Get("book") != "3" || gotQuery.Get("key") != "恩典" || gotQuery.Get("gb") != "0" {
		t.Errorf("unexpected request params: %v", gotQuery)
	}
}

func TestCommentarySearchClient_EmptyAndTooMany(t *testing.T) {
	tests := []struct {
		name string
		body string
		want error // nil = success with 0 records
	}{
		{"empty", `{"status":"success","record_count":0}`, nil},
		{"too many", `{"status":"Fail:record count > 500"}`, ErrCommentarySearchTooMany},
		{"api status", `{"status":"error","record_count":0}`, ErrAPIStatus},
		{"invalid json", `not json`, ErrInvalidJSON},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(tt.body))
			}))
			defer server.Close()

			got, err := commentarySearchClientForTest(server).FetchCommentarySearch(
				context.Background(), SSCQuery{Sources: []int{3}, Query: "神"})
			if tt.want == nil {
				if err != nil || got.RecordCount != 0 || len(got.Records) != 0 {
					t.Errorf("want empty success, got %+v err %v", got, err)
				}
				return
			}
			if !errors.Is(err, tt.want) {
				t.Errorf("want %v, got %v", tt.want, err)
			}
		})
	}
}

func TestCommentarySearchClient_InvalidQuery(t *testing.T) {
	_, err := NewCommentarySearchClient(nil).FetchCommentarySearch(context.Background(), SSCQuery{})
	if !errors.Is(err, ErrInvalidCommentarySearchQuery) {
		t.Errorf("want ErrInvalidCommentarySearchQuery, got %v", err)
	}
}
