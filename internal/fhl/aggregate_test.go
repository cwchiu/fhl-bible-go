package fhl

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestAggregateRecords_ByBookDedupeAndSort(t *testing.T) {
	records := []SearchRec{
		{ID: 1, Chinese: "創", English: "Gen", Chapter: 1, Verse: 1},
		{ID: 2, Chinese: "創", English: "Gen", Chapter: 1, Verse: 2},
		{ID: 2, Chinese: "創", English: "Gen", Chapter: 1, Verse: 2}, // duplicate page overlap
		{ID: 23210, Chinese: "太", English: "Matt", Chapter: 3, Verse: 17},
		{ID: 23211, Chinese: "太", English: "Matt", Chapter: 3, Verse: 18},
		{ID: 23212, Chinese: "太", English: "Matt", Chapter: 4, Verse: 1},
		{ID: 100, Chinese: "出", English: "Ex", Chapter: 1, Verse: 1},
	}
	aggregate, total, truncated := aggregateRecords(records, AggregateOptions{CountByBook: true}, resolveCanonicalBook)
	if total != 6 || truncated {
		t.Fatalf("want total 6 truncated false, got total=%d truncated=%v", total, truncated)
	}
	if aggregate.Mode != "count_by_book" || len(aggregate.Counts) != 3 {
		t.Fatalf("unexpected aggregate: %+v", aggregate)
	}
	// Matt 3 first; Gen and Ex tie at... Gen=2, Ex=1.
	want := []struct {
		id, count int
		name      string
	}{{40, 3, "馬太福音"}, {1, 2, "創世記"}, {2, 1, "出埃及記"}}
	for i, w := range want {
		got := aggregate.Counts[i]
		if got.BookID != w.id || got.Count != w.count || got.Name != w.name || got.Chapter != nil {
			t.Errorf("counts[%d] = %+v, want id=%d count=%d name=%s", i, got, w.id, w.count, w.name)
		}
	}
}

func TestAggregateRecords_ByChapterAndTop(t *testing.T) {
	records := []SearchRec{
		{Chinese: "詩", English: "Ps", Chapter: 23, Verse: 1},
		{Chinese: "詩", English: "Ps", Chapter: 23, Verse: 2},
		{Chinese: "詩", English: "Ps", Chapter: 1, Verse: 1},
		{Chinese: "創", English: "Gen", Chapter: 1, Verse: 1},
		{Chinese: "創", English: "Gen", Chapter: 1, Verse: 2},
	}
	aggregate, total, truncated := aggregateRecords(records, AggregateOptions{TopChapters: 2}, resolveCanonicalBook)
	if total != 5 || !truncated {
		t.Fatalf("want total 5 truncated true, got total=%d truncated=%v", total, truncated)
	}
	if len(aggregate.Counts) != 2 {
		t.Fatalf("want 2 groups, got %+v", aggregate.Counts)
	}
	// Tie at 2: Genesis (book 1) before Psalms (book 19).
	if aggregate.Counts[0].BookID != 1 || *aggregate.Counts[0].Chapter != 1 {
		t.Errorf("unexpected first group: %+v", aggregate.Counts[0])
	}
	if aggregate.Counts[1].BookID != 19 || *aggregate.Counts[1].Chapter != 23 || aggregate.Counts[1].Name != "詩篇" {
		t.Errorf("unexpected second group: %+v", aggregate.Counts[1])
	}
}

func TestAggregateOptions_Validation(t *testing.T) {
	tests := []struct {
		name  string
		query SEQuery
	}{
		{"two modes", SEQuery{Query: "愛", Aggregate: AggregateOptions{CountByBook: true, TopBooks: 3}}},
		{"with count-only", SEQuery{Query: "愛", CountOnly: true, Aggregate: AggregateOptions{CountByBook: true}}},
		{"with limit", SEQuery{Query: "愛", Limit: 100, Aggregate: AggregateOptions{CountByBook: true}}},
		{"with offset", SEQuery{Query: "愛", Offset: 10, Aggregate: AggregateOptions{TopChapters: 5}}},
		{"negative top", SEQuery{Query: "愛", Aggregate: AggregateOptions{TopBooks: -1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.query.Validate(); err == nil {
				t.Errorf("want validation error, got nil")
			}
		})
	}
	if err := (SEQuery{Query: "愛", Aggregate: AggregateOptions{CountByChapter: true}}).Validate(); err != nil {
		t.Errorf("valid aggregate query rejected: %v", err)
	}
}

// aggregatePageBody builds an index-only page of n Genesis records
// starting at verse start (chapter 1), for pagination fixtures.
func aggregatePageBody(start, n int) string {
	var b strings.Builder
	fmt.Fprintf(&b, `{"status":"success","orig":"0","key":"神","record_count":%d,"record":[`, n)
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"id":%d,"chineses":"創","engs":"Gen","chap":1,"sec":%d}`, start+i, start+i)
	}
	b.WriteString(`]}`)
	return b.String()
}

func TestSearchClient_FetchSearch_AggregatePaginates(t *testing.T) {
	var offsets []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		offsets = append(offsets, q.Get("offset"))
		if q.Get("index_only") != "1" || q.Get("limit") != "500" {
			t.Errorf("aggregate must page index-only with limit=500, got %v", q)
		}
		w.Header().Set("Content-Type", "application/json")
		if q.Get("offset") == "" {
			w.Write([]byte(aggregatePageBody(1, 500)))
		} else {
			// Second page overlaps one record (sec=500) then adds two.
			w.Write([]byte(`{"status":"success","orig":"0","key":"神","record_count":3,"record":[` +
				`{"id":500,"chineses":"創","engs":"Gen","chap":1,"sec":500},` +
				`{"id":501,"chineses":"出","engs":"Ex","chap":1,"sec":1},` +
				`{"id":502,"chineses":"出","engs":"Ex","chap":1,"sec":2}]}`))
		}
	}))
	defer server.Close()

	got, err := searchClientForTest(server).FetchSearch(
		context.Background(),
		SEQuery{Query: "神", Aggregate: AggregateOptions{CountByBook: true}},
	)
	if err != nil {
		t.Fatalf("FetchSearch error: %v", err)
	}
	if got.TotalCount != 502 || got.RecordCount != 502 || got.CountMethod != "distinct_bible_verse" {
		t.Errorf("unexpected aggregate totals: %+v", got)
	}
	if len(got.Records) != 0 || got.Aggregate == nil || len(got.Aggregate.Counts) != 2 {
		t.Fatalf("unexpected aggregate response: %+v", got)
	}
	if got.Aggregate.Counts[0].BookID != 1 || got.Aggregate.Counts[0].Count != 500 {
		t.Errorf("unexpected Genesis count: %+v", got.Aggregate.Counts[0])
	}
	if got.Aggregate.Counts[1].BookID != 2 || got.Aggregate.Counts[1].Count != 2 {
		t.Errorf("unexpected Exodus count: %+v", got.Aggregate.Counts[1])
	}
	if len(offsets) != 2 || offsets[1] != "500" {
		t.Errorf("unexpected page offsets: %v", offsets)
	}
}

func TestApocryphaClient_Aggregate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"success","record_count":3,"record":[` +
			`{"id":1,"chineses":"馬一","engs":"1Mc","chap":1,"sec":1},` +
			`{"id":2,"chineses":"馬一","engs":"1Mc","chap":1,"sec":2},` +
			`{"id":3,"chineses":"比","engs":"Tb","chap":2,"sec":1}]}`))
	}))
	defer server.Close()
	ep, _ := url.Parse(server.URL + "/json/sesub.php")
	client := &ApocryphaClient{httpClient: server.Client(), sesubEndpoint: ep, maxResponseBytes: maxResponseBytes}

	got, err := client.FetchApocryphaSearch(context.Background(),
		SESubQuery{Query: "敬畏", Aggregate: AggregateOptions{TopBooks: 1}})
	if err != nil {
		t.Fatalf("FetchApocryphaSearch error: %v", err)
	}
	if got.TotalCount != 3 || !got.Truncated || got.Aggregate == nil || len(got.Aggregate.Counts) != 1 {
		t.Fatalf("unexpected aggregate: %+v", got)
	}
	top := got.Aggregate.Counts[0]
	if top.BookID != 101 || top.Name != "瑪喀比傳上卷" || top.Count != 2 {
		t.Errorf("unexpected top book: %+v", top)
	}
}

func TestApostolicFathersClient_AggregateChapterIntro(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"success","record_count":3,"record":[` +
			`{"id":0,"chineses":"革利免一書","engs":"1 Clem.","chap":0,"sec":0},` +
			`{"id":1,"chineses":"革利免一書","engs":"1 Clem.","chap":1,"sec":1},` +
			`{"id":2,"chineses":"革利免一書","engs":"1 Clem.","chap":1,"sec":2}]}`))
	}))
	defer server.Close()
	ep, _ := url.Parse(server.URL + "/json/seaf.php")
	client := &ApostolicFathersClient{httpClient: server.Client(), seafEndpoint: ep, maxResponseBytes: maxResponseBytes}

	got, err := client.FetchApostolicFathersSearch(context.Background(),
		SEAFQuery{Query: "敬畏", Aggregate: AggregateOptions{CountByChapter: true}})
	if err != nil {
		t.Fatalf("FetchApostolicFathersSearch error: %v", err)
	}
	if got.TotalCount != 3 || got.Aggregate == nil || len(got.Aggregate.Counts) != 2 {
		t.Fatalf("unexpected aggregate: %+v", got)
	}
	if *got.Aggregate.Counts[0].Chapter != 1 || got.Aggregate.Counts[0].Count != 2 {
		t.Errorf("unexpected chapter 1 group: %+v", got.Aggregate.Counts[0])
	}
	if *got.Aggregate.Counts[1].Chapter != 0 || got.Aggregate.Counts[1].Count != 1 {
		t.Errorf("unexpected intro group: %+v", got.Aggregate.Counts[1])
	}
}
