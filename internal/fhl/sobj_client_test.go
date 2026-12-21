package fhl

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func placesClientForTest(server *httptest.Server) *PlacesClient {
	endpoint, _ := url.Parse(server.URL + "/json/sobj.php")
	return &PlacesClient{
		httpClient:       server.Client(),
		endpoint:         endpoint,
		maxResponseBytes: maxResponseBytes,
	}
}

func TestPlacesClient_SuccessWithDuplicateRelatedAndPolyline(t *testing.T) {
	var gotPath string
	var gotQuery url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		// Upstream repeats the related key (last value wins) and sends
		// numeric fields as strings.
		w.Write([]byte(`{"record_count":"3","record":[` +
			`{"id":"101","ename":"Bethlehem","mname":"Beit Lahm","cname":"伯利恆","c1name":"伯利恆","c2name":"伯利恆","hsnum":1035,"gsnum":0,"otype":"0","objpath":"31.705,35.202","other":"","remark":"","exp5":"大衛的故鄉","is_site":"1","has_collect":"1","related":"first","related":"second"},` +
			`{"id":"102","ename":"Jordan","mname":"","cname":"約旦河","c1name":"","c2name":"","hsnum":null,"gsnum":null,"otype":"1","objpath":"33.2,35.6,32.5,35.5,31.8,35.5","other":"","remark":"","exp5":"","is_site":"1","has_collect":"0","related":null,"related":null},` +
			`{"id":"103","ename":"bread","mname":"","cname":"餅","c1name":"","c2name":"","hsnum":"","gsnum":"","otype":"0","objpath":"","other":"","remark":"","exp5":"","is_site":"0","has_collect":"0","related":"","related":""}` +
			`]}`))
	}))
	defer server.Close()

	got, err := placesClientForTest(server).FetchPlaces(
		context.Background(),
		SObjQuery{Book: 8, Chapter: 1, Verse: "2"},
	)
	if err != nil {
		t.Fatalf("FetchPlaces error: %v", err)
	}
	if got.RecordCount != 3 || len(got.Records) != 3 {
		t.Fatalf("unexpected response: %+v", got)
	}
	site := got.Records[0]
	if site.CName != "伯利恆" || site.EName != "Bethlehem" || site.MName != "Beit Lahm" ||
		site.ObjPath != "31.705,35.202" || site.IsSite != 1 || site.HasCollect != 1 ||
		string(site.HSNum) != "1035" || string(site.Related) != `"second"` {
		t.Errorf("unexpected site record: %+v related=%s hsnum=%s", site, site.Related, site.HSNum)
	}
	river := got.Records[1]
	if river.OType != 1 || river.ObjPath != "33.2,35.6,32.5,35.5,31.8,35.5" {
		t.Errorf("polyline objpath must be preserved verbatim: %+v", river)
	}
	object := got.Records[2]
	if object.IsSite != 0 || object.ObjPath != "" {
		t.Errorf("unexpected object record: %+v", object)
	}
	if gotPath != "/json/sobj.php" || gotQuery.Get("engs") != "Ruth" ||
		gotQuery.Get("chap") != "1" || gotQuery.Get("sec") != "2" {
		t.Errorf("unexpected request: %s?%v", gotPath, gotQuery)
	}
}

func TestPlacesClient_WholeChapterAndEmpty(t *testing.T) {
	var gotQuery url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"success","record_count":0,"record":[]}`))
	}))
	defer server.Close()

	got, err := placesClientForTest(server).FetchPlaces(
		context.Background(),
		SObjQuery{Book: 1, Chapter: 2},
	)
	if err != nil {
		t.Fatalf("FetchPlaces error: %v", err)
	}
	if got.RecordCount != 0 || len(got.Records) != 0 {
		t.Errorf("unexpected empty response: %+v", got)
	}
	if gotQuery.Has("sec") || gotQuery.Get("engs") != "Gen" {
		t.Errorf("whole chapter must omit sec: %v", gotQuery)
	}
}

func TestPlacesClient_InvalidQuery(t *testing.T) {
	client := NewPlacesClient(nil)
	if _, err := client.FetchPlaces(context.Background(), SObjQuery{}); !errors.Is(err, ErrInvalidPlacesQuery) {
		t.Errorf("want ErrInvalidPlacesQuery, got %v", err)
	}
}
