package fhl

import (
	"errors"
	"strings"
	"testing"
)

func TestSSCQuery_Validate(t *testing.T) {
	valid := SSCQuery{Sources: []int{3}, Query: "恩典"}
	if err := valid.Validate(); err != nil {
		t.Errorf("valid query rejected: %v", err)
	}
	tests := []SSCQuery{
		{Sources: []int{3}},                 // missing query
		{Sources: []int{3}, Query: " 恩典"},   // surrounding whitespace
		{Query: "恩典"},                       // no sources
		{Sources: []int{0}, Query: "恩典"},    // non-positive source
		{Sources: []int{3, 3}, Query: "恩典"}, // duplicate source
	}
	for _, q := range tests {
		if err := q.Validate(); !errors.Is(err, ErrInvalidCommentarySearchQuery) {
			t.Errorf("query %+v: want ErrInvalidCommentarySearchQuery, got %v", q, err)
		}
	}
}

func TestSSCQuery_URL(t *testing.T) {
	u, err := SSCQuery{Sources: []int{3, 8}, Query: "恩典", Simplified: true}.URL()
	if err != nil {
		t.Fatalf("URL error: %v", err)
	}
	values := u.Query()
	if values.Get("book") != "3,8" || values.Get("key") != "恩典" || values.Get("gb") != "1" {
		t.Errorf("unexpected URL params: %v", values)
	}
	if !strings.HasPrefix(u.String(), "https://bible.fhl.net/json/ssc.php?") {
		t.Errorf("unexpected URL: %s", u)
	}
}

func TestValidateSSCResponse(t *testing.T) {
	ok := SSCResponse{Status: "success", RecordCount: 1, Records: []CommentarySearchRec{
		{Title: "馬可福音 1章29節 到 1章31節", Tag: 3, BookName: "信望愛站註釋",
			ChineseF: "馬可福音", Engs: "Mark", BeginChapter: 1, BeginVerse: 29, EndChapter: 1, EndVerse: 31},
	}}
	if err := ValidateSSCResponse(ok); err != nil {
		t.Errorf("valid response rejected: %v", err)
	}
	empty := SSCResponse{Status: "success", RecordCount: 0}
	if err := ValidateSSCResponse(empty); err != nil {
		t.Errorf("empty response rejected: %v", err)
	}
	tooMany := SSCResponse{Status: "Fail:record count > 500"}
	if err := ValidateSSCResponse(tooMany); !errors.Is(err, ErrCommentarySearchTooMany) {
		t.Errorf("want ErrCommentarySearchTooMany, got %v", err)
	}
	mismatch := SSCResponse{Status: "success", RecordCount: 2}
	if err := ValidateSSCResponse(mismatch); !errors.Is(err, ErrInvalidSSCResponse) {
		t.Errorf("want ErrInvalidSSCResponse, got %v", err)
	}
}

func TestValidateSSCResponse_WholeBook(t *testing.T) {
	// ssc.php returns 0:0-0:0 for whole-book introductions
	// (e.g. keyword 敬畏 hits 啟示錄/申命記/以賽亞書 introductions).
	whole := SSCResponse{Status: "success", RecordCount: 1, Records: []CommentarySearchRec{
		{Title: "啟示錄", Tag: 3, BookName: "信望愛站註釋",
			ChineseF: "啟示錄", Engs: "Rev"},
	}}
	if err := ValidateSSCResponse(whole); err != nil {
		t.Errorf("whole-book (0:0) response rejected: %v", err)
	}
	if !whole.Records[0].WholeBook() {
		t.Error("all-zero record must report WholeBook")
	}
	partial := []CommentarySearchRec{
		{Title: "x", Tag: 3, BookName: "b", Engs: "Rev", BeginVerse: 1, EndChapter: 1, EndVerse: 1},
		{Title: "x", Tag: 3, BookName: "b", Engs: "Rev", BeginChapter: 1, EndChapter: 1, EndVerse: 1},
		{Title: "x", Tag: 3, BookName: "b", Engs: "Rev", BeginChapter: -1, BeginVerse: -1, EndChapter: -1, EndVerse: -1},
	}
	for _, rec := range partial {
		resp := SSCResponse{Status: "success", RecordCount: 1, Records: []CommentarySearchRec{rec}}
		if err := ValidateSSCResponse(resp); !errors.Is(err, ErrInvalidSSCResponse) {
			t.Errorf("record %+v: want ErrInvalidSSCResponse, got %v", rec, err)
		}
	}
}
