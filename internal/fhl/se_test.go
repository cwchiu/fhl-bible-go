package fhl

import (
	"errors"
	"testing"
)

func TestSEQuery_Validate(t *testing.T) {
	tests := []struct {
		name  string
		query SEQuery
		valid bool
	}{
		{"keyword minimal", SEQuery{Query: "愛"}, true},
		{"keyword with version and limit", SEQuery{Version: "unv", Query: "愛", Limit: 100}, true},
		{"greek strong", SEQuery{Orig: SearchGreek, Query: "26"}, true},
		{"hebrew strong", SEQuery{Orig: SearchHebrew, Query: "157"}, true},
		{"nt range", SEQuery{Query: "愛", Range: SearchRangeNT}, true},
		{"book range", SEQuery{Query: "愛", Range: SearchRangeBooks, RangeFrom: 40, RangeTo: 43}, true},
		{"count only", SEQuery{Query: "愛", CountOnly: true}, true},
		{"index only", SEQuery{Query: "愛", IndexOnly: true}, true},
		{"empty query", SEQuery{}, false},
		{"blank query", SEQuery{Query: "  "}, false},
		{"surrounding whitespace", SEQuery{Query: " 愛"}, false},
		{"bad orig", SEQuery{Orig: 3, Query: "愛"}, false},
		{"greek non-numeric", SEQuery{Orig: SearchGreek, Query: "agape"}, false},
		{"greek zero", SEQuery{Orig: SearchGreek, Query: "0"}, false},
		{"hebrew negative", SEQuery{Orig: SearchHebrew, Query: "-1"}, false},
		{"hebrew leading zero", SEQuery{Orig: SearchHebrew, Query: "0157"}, false},
		{"bad range", SEQuery{Query: "愛", Range: 4}, false},
		{"book range without books", SEQuery{Query: "愛", Range: SearchRangeBooks}, false},
		{"book range from too large", SEQuery{Query: "愛", Range: SearchRangeBooks, RangeFrom: 67, RangeTo: 67}, false},
		{"book range reversed", SEQuery{Query: "愛", Range: SearchRangeBooks, RangeFrom: 43, RangeTo: 40}, false},
		{"books without range mode", SEQuery{Query: "愛", RangeFrom: 40, RangeTo: 43}, false},
		{"negative limit", SEQuery{Query: "愛", Limit: -1}, false},
		{"negative offset", SEQuery{Query: "愛", Offset: -1}, false},
		{"count and index only", SEQuery{Query: "愛", CountOnly: true, IndexOnly: true}, false},
		{"version whitespace", SEQuery{Version: " unv", Query: "愛"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.query.Validate()
			if tt.valid && err != nil {
				t.Errorf("want valid, got error: %v", err)
			}
			if !tt.valid {
				if err == nil {
					t.Errorf("want error, got nil")
				} else if !errors.Is(err, ErrInvalidSearchQuery) {
					t.Errorf("want ErrInvalidSearchQuery, got: %v", err)
				}
			}
		})
	}
}

func TestSEQuery_URL(t *testing.T) {
	q := SEQuery{
		Version: "unv", Orig: SearchGreek, Query: "26",
		Range: SearchRangeBooks, RangeFrom: 40, RangeTo: 66,
		Limit: 50, Offset: 10, Simplified: true, IndexOnly: true,
	}
	u, err := q.URL()
	if err != nil {
		t.Fatalf("URL error: %v", err)
	}
	if u.Scheme != "https" || u.Host != "bible.fhl.net" || u.Path != "/json/se.php" {
		t.Errorf("unexpected endpoint: %s", u)
	}
	want := map[string]string{
		"VERSION": "unv", "orig": "1", "q": "26", "RANGE": "3",
		"range_bid": "40", "range_eid": "66", "limit": "50", "offset": "10",
		"gb": "1", "index_only": "1",
	}
	for k, v := range want {
		if got := u.Query().Get(k); got != v {
			t.Errorf("param %s = %q, want %q", k, got, v)
		}
	}
	if u.Query().Has("count_only") {
		t.Errorf("count_only must be omitted when false")
	}
}

func TestSEQuery_URL_OmitsDefaults(t *testing.T) {
	u, err := SEQuery{Query: "愛", CountOnly: true}.URL()
	if err != nil {
		t.Fatalf("URL error: %v", err)
	}
	for _, k := range []string{"VERSION", "range_bid", "range_eid", "limit", "offset", "index_only"} {
		if u.Query().Has(k) {
			t.Errorf("param %s must be omitted, got %q", k, u.Query().Get(k))
		}
	}
	if got := u.Query().Get("count_only"); got != "1" {
		t.Errorf("count_only = %q, want 1", got)
	}
	if got := u.Query().Get("gb"); got != "0" {
		t.Errorf("gb = %q, want 0", got)
	}
}

func validSEResponse() SEResponse {
	return SEResponse{
		Status: "success", Orig: "0", Key: "愛", RecordCount: 1,
		Records: []SearchRec{{ID: 23210, Chinese: "太", English: "Matt", Chapter: 3, Verse: 17, BibleText: "這是我的愛子"}},
	}
}

func TestValidateSEResponse(t *testing.T) {
	keyword := SEQuery{Query: "愛"}
	if err := ValidateSEResponse(validSEResponse(), keyword); err != nil {
		t.Errorf("valid response rejected: %v", err)
	}

	// count_only: no records, record_count is the total.
	countResp := SEResponse{Status: "success", Orig: "0", Key: "愛", RecordCount: 1234}
	if err := ValidateSEResponse(countResp, SEQuery{Query: "愛", CountOnly: true}); err != nil {
		t.Errorf("count-only response rejected: %v", err)
	}
	// Same payload without count_only must fail the count check.
	if err := ValidateSEResponse(countResp, keyword); !errors.Is(err, ErrInvalidSEResponse) {
		t.Errorf("want ErrInvalidSEResponse for count mismatch, got: %v", err)
	}
	// count_only with records present must fail.
	bad := countResp
	bad.Records = validSEResponse().Records
	if err := ValidateSEResponse(bad, SEQuery{Query: "愛", CountOnly: true}); !errors.Is(err, ErrInvalidSEResponse) {
		t.Errorf("want ErrInvalidSEResponse for count-only with records, got: %v", err)
	}

	// index_only: bible_text absent is fine; without index_only it is not.
	indexResp := validSEResponse()
	indexResp.Records[0].BibleText = ""
	if err := ValidateSEResponse(indexResp, SEQuery{Query: "愛", IndexOnly: true}); err != nil {
		t.Errorf("index-only response rejected: %v", err)
	}
	if err := ValidateSEResponse(indexResp, keyword); !errors.Is(err, ErrInvalidSEResponse) {
		t.Errorf("want ErrInvalidSEResponse for empty bible_text, got: %v", err)
	}

	badStatus := validSEResponse()
	badStatus.Status = "error"
	if err := ValidateSEResponse(badStatus, keyword); !errors.Is(err, ErrAPIStatus) {
		t.Errorf("want ErrAPIStatus, got: %v", err)
	}

	badOrig := validSEResponse()
	badOrig.Orig = "1"
	if err := ValidateSEResponse(badOrig, keyword); !errors.Is(err, ErrInvalidSEResponse) {
		t.Errorf("want ErrInvalidSEResponse for orig mismatch, got: %v", err)
	}

	badRef := validSEResponse()
	badRef.Records[0].Chapter = 0
	if err := ValidateSEResponse(badRef, keyword); !errors.Is(err, ErrInvalidSEResponse) {
		t.Errorf("want ErrInvalidSEResponse for bad reference, got: %v", err)
	}
}
