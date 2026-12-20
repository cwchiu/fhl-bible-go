package fhl

import (
	"errors"
	"strings"
	"testing"
)

func TestSTQuery_Validate(t *testing.T) {
	valid := []STQuery{
		{Book: TopicTorreyZH, Keyword: "信心"},
		{Book: TopicAll, ID: 191},
		{Book: TopicTorreyEN, List: true},
	}
	for _, q := range valid {
		if err := q.Validate(); err != nil {
			t.Errorf("valid query %+v rejected: %v", q, err)
		}
	}
	invalid := []STQuery{
		{Book: TopicTorreyZH},                            // no mode
		{Book: TopicTorreyZH, Keyword: "信心", ID: 191},    // two modes
		{Book: TopicTorreyZH, Keyword: "信心", List: true}, // two modes
		{Book: TopicTorreyZH, ID: 191, List: true},       // two modes
		{Book: 5, Keyword: "信心"},                         // book out of range
		{Book: -1, Keyword: "信心"},                        // book out of range
		{Book: TopicTorreyZH, ID: -1},                    // negative id
		{Book: TopicTorreyZH, Keyword: " 信心"},            // surrounding whitespace
	}
	for _, q := range invalid {
		if err := q.Validate(); !errors.Is(err, ErrInvalidTopicQuery) {
			t.Errorf("query %+v: want ErrInvalidTopicQuery, got %v", q, err)
		}
	}
}

func TestSTQuery_URL(t *testing.T) {
	u, err := STQuery{Book: TopicAll, Keyword: "信心", CountOnly: true, Simplified: true}.URL()
	if err != nil {
		t.Fatalf("URL error: %v", err)
	}
	values := u.Query()
	if values.Get("N") != "4" || values.Get("keyword") != "信心" ||
		values.Get("count_only") != "1" || values.Get("gb") != "1" || values.Has("k") {
		t.Errorf("unexpected URL params: %v", values)
	}
	if !strings.HasPrefix(u.String(), "https://bible.fhl.net/json/st.php?") {
		t.Errorf("unexpected URL: %s", u)
	}

	u, err = STQuery{Book: TopicTorreyZH, ID: 191}.URL()
	if err != nil {
		t.Fatalf("URL error: %v", err)
	}
	if u.Query().Get("k") != "191" || u.Query().Has("keyword") {
		t.Errorf("unexpected id URL params: %v", u.Query())
	}

	u, err = STQuery{Book: TopicTorreyEN, List: true}.URL()
	if err != nil {
		t.Fatalf("URL error: %v", err)
	}
	if u.Query().Get("N") != "0" || u.Query().Has("keyword") || u.Query().Has("k") {
		t.Errorf("unexpected list URL params: %v", u.Query())
	}
}

func TestParseTopicBook(t *testing.T) {
	for name, want := range map[string]int{
		"torrey-en": 0, "naves-en": 1, "torrey-zh": 2, "naves-zh": 3, "all": 4,
	} {
		got, ok := ParseTopicBook(name)
		if !ok || got != want || TopicBookName(got) != name {
			t.Errorf("ParseTopicBook(%q) = %d, %v; want %d", name, got, ok, want)
		}
	}
	if _, ok := ParseTopicBook("torrey"); ok {
		t.Error("unknown book name must not parse")
	}
}

func TestValidateSTResponse(t *testing.T) {
	ok := STResponse{Status: "success", RecordCount: 1, Records: []TopicRec{
		{Book: 2, ID: "T0000191", Topic: "信心", Text: " - 是所望之事的實底\r\n     #來 11:1|"},
	}}
	if err := ValidateSTResponse(ok, false); err != nil {
		t.Errorf("valid response rejected: %v", err)
	}
	empty := STResponse{Status: "success", RecordCount: 0}
	if err := ValidateSTResponse(empty, false); err != nil {
		t.Errorf("empty response rejected: %v", err)
	}
	countOnly := STResponse{Status: "success", RecordCount: 3}
	if err := ValidateSTResponse(countOnly, true); err != nil {
		t.Errorf("count-only response rejected: %v", err)
	}
	if err := ValidateSTResponse(countOnly, false); !errors.Is(err, ErrInvalidSTResponse) {
		t.Errorf("count mismatch: want ErrInvalidSTResponse, got %v", err)
	}
	badBook := STResponse{Status: "success", RecordCount: 1, Records: []TopicRec{
		{Book: 4, ID: "T1", Topic: "x"},
	}}
	if err := ValidateSTResponse(badBook, false); !errors.Is(err, ErrInvalidSTResponse) {
		t.Errorf("book 4 record: want ErrInvalidSTResponse, got %v", err)
	}
	if err := ValidateSTResponse(STResponse{Status: "error"}, false); !errors.Is(err, ErrAPIStatus) {
		t.Errorf("want ErrAPIStatus, got %v", err)
	}
}

func TestRepairSTListJSON(t *testing.T) {
	// Malformed list mode: empty book, text carries the book number.
	broken := []byte(`{"status":"success","N":0,"k":0,"keyword":null,"record_count":2,"record":[` +
		`{"book":,"id":"T0000628","topic":"Zebulun, The Tribe of","text":"0"},` +
		`{"book":,"id":"T0000191","topic":"信心","text":"2"}]}`)
	repaired := string(repairSTListJSON(broken))
	for _, want := range []string{
		`{"book":0,"id":"T0000628","topic":"Zebulun, The Tribe of","text":"0"}`,
		`{"book":2,"id":"T0000191","topic":"信心","text":"2"}`,
	} {
		if !strings.Contains(repaired, want) {
			t.Errorf("repaired JSON missing %q, got: %s", want, repaired)
		}
	}
	resp, err := decodeSTResponse(broken)
	if err != nil {
		t.Fatalf("decode repaired list: %v", err)
	}
	if resp.Records[0].Book != 0 || resp.Records[1].Book != 2 {
		t.Errorf("book must come from text field, got %+v", resp.Records)
	}

	// Well-formed responses pass through unchanged.
	normal := []byte(`{"status":"success","N":2,"k":0,"keyword":"信心","record_count":1,` +
		`"record":[{"book":2,"id":"T0000191","topic":"信心","text":" - 實底 #來 11:1|"}]}`)
	if got := repairSTListJSON(normal); string(got) != string(normal) {
		t.Errorf("well-formed JSON must be unchanged, got: %s", got)
	}
}
