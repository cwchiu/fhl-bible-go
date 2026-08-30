package fhl

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func wordAnalysisClientForTest(server *httptest.Server) *WordAnalysisClient {
	ep, _ := url.Parse(server.URL + "/json/qp.php")
	return &WordAnalysisClient{
		httpClient:       server.Client(),
		endpoint:         ep,
		maxResponseBytes: maxResponseBytes,
	}
}

func successQPBody(t *testing.T) []byte {
	t.Helper()
	resp := QPResponse{
		Status:      "success",
		RecordCount: 2,
		N:           1,
		Records: []WordRec{
			{
				ID:        10,
				English:   "Gen",
				Chapter:   1,
				Verse:     10,
				WordIndex: 0,
				Word:      "וַיִּקְרָא אֱלֹהִים",
				Explain:   "上帝稱旱地",
				ChineseS:  "創",
				ChineseF:  "創世記",
			},
			{
				ID:        10,
				English:   "Gen",
				Chapter:   1,
				Verse:     10,
				WordIndex: 1,
				Word:      "וַיִּקְרָא",
				StrongNum: "07121",
				ProType:   "",
				WordForm:  "動詞，Qal 敘述式 3 單陽",
				Original:  "קָרָא",
				Explain:   "喊叫、召集、稱呼",
			},
		},
	}
	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal test body: %v", err)
	}
	return b
}

func TestWordAnalysisClient_FetchWordAnalysis_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(successQPBody(t))
	}))
	defer server.Close()

	got, err := wordAnalysisClientForTest(server).FetchWordAnalysis(
		context.Background(),
		QPQuery{Book: 1, Chapter: 1, Verse: 10},
	)
	if err != nil {
		t.Fatalf("FetchWordAnalysis error: %v", err)
	}
	if got.RecordCount != 2 || len(got.Records) != 2 {
		t.Errorf("want 2 records, got %d", len(got.Records))
	}
	if got.Records[0].WordIndex != 0 {
		t.Errorf("first record wid = %d, want 0", got.Records[0].WordIndex)
	}
	if got.Records[1].StrongNum != "07121" {
		t.Errorf("sn = %q, want 07121", got.Records[1].StrongNum)
	}
}

func TestWordAnalysisClient_FetchWordAnalysis_EmptyRecords(t *testing.T) {
	resp := QPResponse{Status: "success", RecordCount: 0, Records: []WordRec{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		b, _ := json.Marshal(resp)
		w.Write(b)
	}))
	defer server.Close()

	got, err := wordAnalysisClientForTest(server).FetchWordAnalysis(
		context.Background(),
		QPQuery{Book: 1, Chapter: 1, Verse: 1},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got.Records) != 0 {
		t.Errorf("want 0 records, got %d", len(got.Records))
	}
}

func TestWordAnalysisClient_FetchWordAnalysis_NonJSONContentType_ValidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write(successQPBody(t))
	}))
	defer server.Close()

	_, err := wordAnalysisClientForTest(server).FetchWordAnalysis(
		context.Background(),
		QPQuery{Book: 1, Chapter: 1, Verse: 10},
	)
	if err != nil {
		t.Errorf("want success for text/html with valid JSON body, got: %v", err)
	}
}

func TestWordAnalysisClient_FetchWordAnalysis_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	_, err := wordAnalysisClientForTest(server).FetchWordAnalysis(
		context.Background(),
		QPQuery{Book: 1, Chapter: 1, Verse: 1},
	)
	if err == nil {
		t.Error("want error for 500 status")
	}
}

func TestWordAnalysisClient_FetchWordAnalysis_MalformedJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`not json`))
	}))
	defer server.Close()

	_, err := wordAnalysisClientForTest(server).FetchWordAnalysis(
		context.Background(),
		QPQuery{Book: 1, Chapter: 1, Verse: 1},
	)
	if err == nil {
		t.Error("want error for malformed JSON")
	}
}

func TestWordAnalysisClient_FetchWordAnalysis_FailStatus(t *testing.T) {
	body := `{"status":"Fail:engs error!"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	}))
	defer server.Close()

	_, err := wordAnalysisClientForTest(server).FetchWordAnalysis(
		context.Background(),
		QPQuery{Book: 1, Chapter: 1, Verse: 1},
	)
	if err == nil {
		t.Error("want error for Fail status")
	}
	if !errors.Is(err, ErrAPIStatus) {
		t.Errorf("want ErrAPIStatus, got: %v", err)
	}
}

func TestWordAnalysisClient_FetchWordAnalysis_InvalidQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer server.Close()

	_, err := wordAnalysisClientForTest(server).FetchWordAnalysis(
		context.Background(),
		QPQuery{Book: 0, Chapter: 1, Verse: 1},
	)
	if err == nil {
		t.Error("want error for invalid query")
	}
}
