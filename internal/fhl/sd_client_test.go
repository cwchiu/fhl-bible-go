package fhl

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func dictClientForTest(server *httptest.Server) *DictClient {
	ep, _ := url.Parse(server.URL + "/json/sd.php")
	return &DictClient{
		httpClient:       server.Client(),
		endpoint:         ep,
		maxResponseBytes: maxResponseBytes,
	}
}

const sdSuccessBody = `{"status":"success","record_count":1,"record":[{"sn":"00026","dic_text":"26 agape\r\n\r\n源自 SNG00025","edic_text":"26 agape\n\nfrom 25","dic_type":0,"orig":"ἀγάπη","same":[{"word":"ἀγαπάω","csn":"00025","ccnt":"143","cexp":"愛"}]}]}`

func TestDictClient_FetchDict_Success(t *testing.T) {
	var gotQuery url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(sdSuccessBody))
	}))
	defer server.Close()

	got, err := dictClientForTest(server).FetchDict(context.Background(),
		SDQuery{Testament: DictNT, SN: 26})
	if err != nil {
		t.Fatalf("FetchDict: %v", err)
	}
	if gotQuery.Get("N") != "0" || gotQuery.Get("k") != "26" || gotQuery.Get("gb") != "0" {
		t.Errorf("unexpected request params %v", gotQuery)
	}
	if len(got.Records) != 1 || got.Records[0].Original != "ἀγάπη" ||
		len(got.Records[0].SameWords) != 1 || got.Records[0].SameWords[0].CCount != "143" {
		t.Errorf("unexpected response %+v", got)
	}
}

func TestDictClient_FetchDict_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"success","record_count":0}`))
	}))
	defer server.Close()

	got, err := dictClientForTest(server).FetchDict(context.Background(),
		SDQuery{Testament: DictNT, SN: 99999})
	if err != nil {
		t.Fatalf("FetchDict: %v", err)
	}
	if got.RecordCount != 0 || len(got.Records) != 0 {
		t.Errorf("want empty result, got %+v", got)
	}
}

func TestDictClient_FetchDict_Errors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   error
	}{
		{"http 403", http.StatusForbidden, "forbidden", ErrUnexpectedStatus},
		{"bad json", http.StatusOK, "not json", ErrInvalidJSON},
		{"api fail", http.StatusOK, `{"status":"fail","record_count":0}`, ErrAPIStatus},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				w.Write([]byte(tt.body))
			}))
			defer server.Close()

			_, err := dictClientForTest(server).FetchDict(context.Background(),
				SDQuery{Testament: DictNT, SN: 26})
			if !errors.Is(err, tt.want) {
				t.Errorf("want %v, got %v", tt.want, err)
			}
		})
	}

	// Invalid query is rejected before any request.
	if _, err := NewDictClient(nil).FetchDict(context.Background(),
		SDQuery{Testament: DictNT, SN: 0}); !errors.Is(err, ErrInvalidDictQuery) {
		t.Errorf("want ErrInvalidDictQuery, got %v", err)
	}
}
