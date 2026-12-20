package fhl

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func topicClientForTest(server *httptest.Server) *TopicClient {
	ep, _ := url.Parse(server.URL + "/json/st.php")
	return &TopicClient{
		httpClient:       server.Client(),
		endpoint:         ep,
		maxResponseBytes: maxResponseBytes,
	}
}

func TestTopicClient_KeywordSuccess(t *testing.T) {
	var gotQuery url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"success","N":2,"k":0,"keyword":"信心","record_count":1,` +
			`"record":[{"book":2,"id":"T0000191","topic":"信心","text":" - 是所望之事的實底\r\n     #來 11:1|"}]}`))
	}))
	defer server.Close()

	got, err := topicClientForTest(server).FetchTopic(
		context.Background(),
		STQuery{Book: TopicTorreyZH, Keyword: "信心"},
	)
	if err != nil {
		t.Fatalf("FetchTopic error: %v", err)
	}
	if got.RecordCount != 1 || got.Records[0].Topic != "信心" || got.Records[0].Book != 2 {
		t.Errorf("unexpected response: %+v", got)
	}
	if gotQuery.Get("N") != "2" || gotQuery.Get("keyword") != "信心" || gotQuery.Get("gb") != "0" {
		t.Errorf("unexpected request params: %v", gotQuery)
	}
}

func TestTopicClient_ListRepairsMalformedJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Verbatim shape of the upstream list-mode bug, mixed books (N=4).
		w.Write([]byte("{\n\"status\":\"success\",\n\"N\":4,\"k\":0,\"keyword\":null,\n\"record_count\":2,\n" +
			"\"record\":[{\"book\":,\n\"id\":\"T0000628\",\n\"topic\":\"Zebulun, The Tribe of\",\n\"text\":\"0\"}," +
			"{\"book\":,\n\"id\":\"T0000191\",\n\"topic\":\"信心\",\n\"text\":\"2\"}]}"))
	}))
	defer server.Close()

	got, err := topicClientForTest(server).FetchTopic(
		context.Background(),
		STQuery{Book: TopicAll, List: true},
	)
	if err != nil {
		t.Fatalf("FetchTopic list error: %v", err)
	}
	if len(got.Records) != 2 || got.Records[0].Book != 0 || got.Records[1].Book != 2 {
		t.Errorf("book must be repaired from text field, got %+v", got.Records)
	}
	if got.Records[0].Text != "" || got.Records[1].Text != "" {
		t.Errorf("list mode text (book number) must be cleared, got %+v", got.Records)
	}
}

func TestTopicClient_CountOnlyAndEmpty(t *testing.T) {
	tests := []struct {
		name  string
		body  string
		query STQuery
		count int
	}{
		{"count only", `{"status":"success","N":2,"k":0,"keyword":"信心","record_count":1}`,
			STQuery{Book: TopicTorreyZH, Keyword: "信心", CountOnly: true}, 1},
		{"empty", `{"status":"success","N":2,"k":0,"keyword":"zzz","record_count":0,"record":[]}`,
			STQuery{Book: TopicTorreyZH, Keyword: "zzz"}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(tt.body))
			}))
			defer server.Close()

			got, err := topicClientForTest(server).FetchTopic(context.Background(), tt.query)
			if err != nil {
				t.Fatalf("FetchTopic error: %v", err)
			}
			if got.RecordCount != tt.count {
				t.Errorf("want count %d, got %d", tt.count, got.RecordCount)
			}
		})
	}
}

func TestTopicClient_InvalidQuery(t *testing.T) {
	_, err := NewTopicClient(nil).FetchTopic(context.Background(), STQuery{})
	if !errors.Is(err, ErrInvalidTopicQuery) {
		t.Errorf("want ErrInvalidTopicQuery, got %v", err)
	}
}
