package fhl

import (
	"errors"
	"strings"
	"testing"
)

func TestApocryphaBooks_Table(t *testing.T) {
	if len(ApocryphaBooks) != 15 {
		t.Fatalf("want 15 apocrypha books, got %d", len(ApocryphaBooks))
	}
	seen := map[string]bool{}
	for i, book := range ApocryphaBooks {
		if book.ID != 101+i {
			t.Errorf("book %d: want ID %d, got %d", i, 101+i, book.ID)
		}
		for _, name := range []string{book.Chinese, book.Name, book.Engs} {
			if name == "" || seen[name] {
				t.Errorf("book %d: empty or duplicate name %q", book.ID, name)
			}
			seen[name] = true
		}
	}
	// 以斯帖補編 engs "Re" collides with Revelation outside this table.
	last := ApocryphaBooks[14]
	if last.Chinese != "斯補" || last.Name != "以斯帖補編" || last.Engs != "Re" {
		t.Errorf("unexpected last book: %+v", last)
	}
}

func TestParseApocryphaBook_ThreeNames(t *testing.T) {
	for _, name := range []string{"馬一", "瑪喀比傳上卷", "1Mc"} {
		book, ok := ParseApocryphaBook(name)
		if !ok || book.ID != 101 {
			t.Errorf("ParseApocryphaBook(%q) = %+v, %v; want ID 101", name, book, ok)
		}
	}
	for _, name := range []string{"比", "多比傳", "Tb"} {
		book, ok := ParseApocryphaBook(name)
		if !ok || book.ID != 103 {
			t.Errorf("ParseApocryphaBook(%q) = %+v, %v; want ID 103", name, book, ok)
		}
	}
	for _, name := range []string{"斯補", "以斯帖補編", "Re"} {
		book, ok := ParseApocryphaBook(name)
		if !ok || book.ID != 115 {
			t.Errorf("ParseApocryphaBook(%q) = %+v, %v; want ID 115", name, book, ok)
		}
	}
	// Every book must resolve by all three names.
	for _, want := range ApocryphaBooks {
		for _, name := range []string{want.Chinese, want.Name, want.Engs} {
			if book, ok := ParseApocryphaBook(name); !ok || book != want {
				t.Errorf("ParseApocryphaBook(%q) = %+v, %v; want %+v", name, book, ok, want)
			}
		}
	}
	for _, name := range []string{"", "創", "Gen", "瑪喀比傳", "1mc", "馬"} {
		if _, ok := ParseApocryphaBook(name); ok {
			t.Errorf("ParseApocryphaBook(%q) must not resolve", name)
		}
	}
}

func TestQSubQuery_ValidateAndURL(t *testing.T) {
	u, err := QSubQuery{BookID: 101, Chapter: 1, Verse: "1", Version: "c1933"}.URL()
	if err != nil {
		t.Fatalf("URL error: %v", err)
	}
	values := u.Query()
	if values.Get("chineses") != "馬一" || values.Get("chap") != "1" ||
		values.Get("sec") != "1" || values.Get("version") != "c1933" {
		t.Errorf("unexpected URL params: %v", values)
	}
	// bid is ignored upstream and gb breaks chineses parsing: send neither.
	if values.Has("bid") || values.Has("gb") {
		t.Errorf("qsub URL must not carry bid/gb: %v", values)
	}
	if !strings.HasPrefix(u.String(), "https://bible.fhl.net/json/qsub.php?") {
		t.Errorf("unexpected URL: %s", u)
	}

	// Whole chapter: sec omitted. Range: sec passed through.
	u, err = QSubQuery{BookID: 103, Chapter: 2}.URL()
	if err != nil {
		t.Fatalf("URL error: %v", err)
	}
	if u.Query().Get("chineses") != "比" || u.Query().Has("sec") || u.Query().Has("version") {
		t.Errorf("unexpected whole-chapter params: %v", u.Query())
	}
	u, err = QSubQuery{BookID: 101, Chapter: 1, Verse: "1-5", Version: "chdc"}.URL()
	if err != nil {
		t.Fatalf("URL error: %v", err)
	}
	if u.Query().Get("sec") != "1-5" || u.Query().Get("version") != "chdc" {
		t.Errorf("unexpected range params: %v", u.Query())
	}

	invalid := []QSubQuery{
		{BookID: 100, Chapter: 1},                    // below apocrypha range
		{BookID: 116, Chapter: 1},                    // above apocrypha range
		{BookID: 1, Chapter: 1},                      // canonical book
		{BookID: 101, Chapter: 0},                    // chapter required
		{BookID: 101, Chapter: 1, Verse: "0"},        // verse must be positive
		{BookID: 101, Chapter: 1, Verse: "5-1"},      // descending range
		{BookID: 101, Chapter: 1, Verse: "1,3"},      // list not supported
		{BookID: 101, Chapter: 1, Verse: " 1"},       // whitespace
		{BookID: 101, Chapter: 1, Version: "unv"},    // unsupported version
		{BookID: 101, Chapter: 1, Version: " c1933"}, // whitespace version
	}
	for _, q := range invalid {
		if err := q.Validate(); !errors.Is(err, ErrInvalidApocryphaQuery) {
			t.Errorf("query %+v: want ErrInvalidApocryphaQuery, got %v", q, err)
		}
	}
}

func TestSESubQuery_ValidateAndURL(t *testing.T) {
	u, err := SESubQuery{Version: "c1933", Query: "敬畏", Limit: 50}.URL()
	if err != nil {
		t.Fatalf("URL error: %v", err)
	}
	values := u.Query()
	if values.Get("q") != "敬畏" || values.Get("VERSION") != "c1933" ||
		values.Get("RANGE") != "0" || values.Get("limit") != "50" || values.Get("gb") != "0" {
		t.Errorf("unexpected URL params: %v", values)
	}
	if values.Has("range_bid") || values.Has("range_eid") || values.Has("offset") {
		t.Errorf("unexpected range/offset params: %v", values)
	}
	if !strings.HasPrefix(u.String(), "https://bible.fhl.net/json/sesub.php?") {
		t.Errorf("unexpected URL: %s", u)
	}

	u, err = SESubQuery{
		Version: "chdc", Query: "敬畏", RangeFrom: 101, RangeTo: 103,
		Limit: 2, Offset: 4, IndexOnly: true, Simplified: true,
	}.URL()
	if err != nil {
		t.Fatalf("URL error: %v", err)
	}
	values = u.Query()
	if values.Get("RANGE") != "3" || values.Get("range_bid") != "101" ||
		values.Get("range_eid") != "103" || values.Get("offset") != "4" ||
		values.Get("index_only") != "1" || values.Get("gb") != "1" ||
		values.Get("VERSION") != "chdc" {
		t.Errorf("unexpected ranged URL params: %v", values)
	}

	invalid := []SESubQuery{
		{Query: ""},                                     // query required
		{Query: " 敬畏"},                                  // surrounding whitespace
		{Query: "敬畏", Version: "unv"},                   // unsupported version
		{Query: "敬畏", RangeFrom: 101},                   // unpaired range
		{Query: "敬畏", RangeTo: 103},                     // unpaired range
		{Query: "敬畏", RangeFrom: 103, RangeTo: 101},     // from > to
		{Query: "敬畏", RangeFrom: 1, RangeTo: 103},       // canonical book ID
		{Query: "敬畏", RangeFrom: 101, RangeTo: 116},     // above range
		{Query: "敬畏", Limit: -1},                        // negative limit
		{Query: "敬畏", Offset: -1},                       // negative offset
		{Query: "敬畏", CountOnly: true, IndexOnly: true}, // mutually exclusive
	}
	for _, q := range invalid {
		if err := q.Validate(); !errors.Is(err, ErrInvalidApocryphaQuery) {
			t.Errorf("query %+v: want ErrInvalidApocryphaQuery, got %v", q, err)
		}
	}
}

func TestValidateApocryphaResponses(t *testing.T) {
	ok := QSubResponse{Status: "success", RecordCount: 1, Version: "c1933",
		Records: []ApocryphaVerse{{English: "1Mc", Chinese: "馬一", Chapter: 1, Verse: 1, BibleText: "經文"}}}
	if err := ValidateQSubResponse(ok); err != nil {
		t.Errorf("valid qsub response rejected: %v", err)
	}
	if err := ValidateQSubResponse(QSubResponse{Status: "error"}); !errors.Is(err, ErrAPIStatus) {
		t.Errorf("want ErrAPIStatus, got %v", err)
	}
	mismatch := ok
	mismatch.RecordCount = 2
	if err := ValidateQSubResponse(mismatch); !errors.Is(err, ErrInvalidQSubResponse) {
		t.Errorf("count mismatch: want ErrInvalidQSubResponse, got %v", err)
	}

	search := SESubResponse{Status: "success", RecordCount: 1,
		Records: []SearchRec{{ID: 1, Chinese: "馬一", English: "1Mc", Chapter: 1, Verse: 1, BibleText: "敬畏"}}}
	if err := ValidateSESubResponse(search, SESubQuery{Query: "敬畏"}); err != nil {
		t.Errorf("valid sesub response rejected: %v", err)
	}
	countOnly := SESubResponse{Status: "success", RecordCount: 7}
	if err := ValidateSESubResponse(countOnly, SESubQuery{Query: "敬畏", CountOnly: true}); err != nil {
		t.Errorf("count-only response rejected: %v", err)
	}
	if err := ValidateSESubResponse(countOnly, SESubQuery{Query: "敬畏"}); !errors.Is(err, ErrInvalidSESubResponse) {
		t.Errorf("count mismatch: want ErrInvalidSESubResponse, got %v", err)
	}
	indexOnly := SESubResponse{Status: "success", RecordCount: 1,
		Records: []SearchRec{{ID: 1, Chinese: "馬一", English: "1Mc", Chapter: 1, Verse: 1}}}
	if err := ValidateSESubResponse(indexOnly, SESubQuery{Query: "敬畏", IndexOnly: true}); err != nil {
		t.Errorf("index-only response rejected: %v", err)
	}
	if err := ValidateSESubResponse(indexOnly, SESubQuery{Query: "敬畏"}); !errors.Is(err, ErrInvalidSESubResponse) {
		t.Errorf("empty bible_text: want ErrInvalidSESubResponse, got %v", err)
	}
}

func TestStripHTMLTags(t *testing.T) {
	tests := map[string]string{
		"<p>經文</p>":              "經文",
		"<p><u>敬畏</u>耶和華</p>":    "敬畏耶和華",
		"  <p>甲</p>\n<p>乙</p>  ": "甲\n乙",
		"甲&amp;乙&nbsp;丙":         "甲&乙 丙",
		"沒有標籤":                   "沒有標籤",
	}
	for in, want := range tests {
		if got := stripHTMLTags(in); got != want {
			t.Errorf("stripHTMLTags(%q) = %q, want %q", in, got, want)
		}
	}
}
