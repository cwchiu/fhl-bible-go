package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

func commentarySearchResponse(n int) fhl.SSCResponse {
	records := make([]fhl.CommentarySearchRec, n)
	for i := range records {
		records[i] = fhl.CommentarySearchRec{
			Title: fmt.Sprintf("馬可福音 1章%d節", i+1), Tag: 3,
			BookName: "信望愛站註釋", ChineseF: "馬可福音", Engs: "Mark",
			BeginChapter: 1, BeginVerse: i + 1, EndChapter: 1, EndVerse: i + 1,
		}
	}
	return fhl.SSCResponse{Status: "success", RecordCount: n, Records: records}
}

func TestNewCommentarySearchPage(t *testing.T) {
	resp := commentarySearchResponse(286)
	page := NewCommentarySearchPage(resp, 50, 0)
	if page.Total != 286 || len(page.Records) != 50 {
		t.Errorf("want total 286 page 50, got %+v", page)
	}
	page = NewCommentarySearchPage(resp, 50, 250)
	if len(page.Records) != 36 {
		t.Errorf("want last page 36, got %d", len(page.Records))
	}
	page = NewCommentarySearchPage(resp, 0, 280)
	if len(page.Records) != 6 {
		t.Errorf("limit 0 must return all remaining, got %d", len(page.Records))
	}
	page = NewCommentarySearchPage(resp, 50, 999)
	if len(page.Records) != 0 || page.Records == nil {
		t.Errorf("offset beyond total must give empty non-nil slice, got %+v", page.Records)
	}
}

func TestRenderCommentarySearch_Text(t *testing.T) {
	var buf bytes.Buffer
	page := NewCommentarySearchPage(commentarySearchResponse(286), 50, 0)
	if err := RenderCommentarySearch(&buf, FormatText, page); err != nil {
		t.Fatalf("render error: %v", err)
	}
	out := buf.String()
	if !strings.HasPrefix(out, "共 286 筆，顯示 1–50\n") {
		t.Errorf("want count header, got: %q", out[:60])
	}
	if !strings.Contains(out, "取內文範例：fhl-bible-go commentary --book 41 --chapter 1 --verse 1 --source 3") {
		t.Errorf("want example command with book ID 41 (Mark), got tail: %q", out[len(out)-120:])
	}
}

func TestRenderCommentarySearch_TextEmptyAndUnknownEngs(t *testing.T) {
	var buf bytes.Buffer
	page := NewCommentarySearchPage(fhl.SSCResponse{Status: "success"}, 50, 0)
	if err := RenderCommentarySearch(&buf, FormatText, page); err != nil {
		t.Fatalf("render error: %v", err)
	}
	if buf.String() != "共 0 筆，顯示 0–0\n" {
		t.Errorf("unexpected empty output: %q", buf.String())
	}

	resp := commentarySearchResponse(1)
	resp.Records[0].Engs = "Xyz"
	buf.Reset()
	if err := RenderCommentarySearch(&buf, FormatText, NewCommentarySearchPage(resp, 50, 0)); err != nil {
		t.Fatalf("render error: %v", err)
	}
	// Issue #55: an unrecognized upstream engs must never be echoed
	// into the copy-paste shell example; the example is omitted.
	if strings.Contains(buf.String(), "Xyz") || strings.Contains(buf.String(), "取內文範例") {
		t.Errorf("unknown engs must not enter the shell example, got: %q", buf.String())
	}
}

func TestRenderCommentarySearch_JSON(t *testing.T) {
	var buf bytes.Buffer
	page := NewCommentarySearchPage(commentarySearchResponse(3), 2, 1)
	if err := RenderCommentarySearch(&buf, FormatJSON, page); err != nil {
		t.Fatalf("render error: %v", err)
	}
	if strings.Contains(buf.String(), "取內文範例") {
		t.Error("JSON output must not contain the example line")
	}
	var decoded map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if decoded["total"] != float64(3) || decoded["offset"] != float64(1) || decoded["limit"] != float64(2) {
		t.Errorf("unexpected page fields: %v", decoded)
	}
	if records, ok := decoded["record"].([]any); !ok || len(records) != 2 {
		t.Errorf("want 2 records, got %v", decoded["record"])
	}
}

func TestRenderCommentarySearch_WholeBook(t *testing.T) {
	resp := fhl.SSCResponse{Status: "success", RecordCount: 2, Records: []fhl.CommentarySearchRec{
		{Title: "啟示錄 0章0節", Tag: 3, BookName: "信望愛站註釋", ChineseF: "啟示錄", Engs: "Rev"},
		{Title: "馬可福音 1章29節", Tag: 3, BookName: "信望愛站註釋", ChineseF: "馬可福音", Engs: "Mark",
			BeginChapter: 1, BeginVerse: 29, EndChapter: 1, EndVerse: 29},
	}}
	var buf bytes.Buffer
	if err := RenderCommentarySearch(&buf, FormatText, NewCommentarySearchPage(resp, 50, 0)); err != nil {
		t.Fatalf("render error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "啟示錄（整卷導論） [信望愛站註釋]") {
		t.Errorf("whole-book record must be labelled 整卷導論, got: %q", out)
	}
	if strings.Contains(out, "0章0節") || strings.Contains(out, "--verse 0") {
		t.Errorf("output must not show 0:0 or suggest --verse 0, got: %q", out)
	}
	// Example skips the whole-book record and uses the first verse record.
	if !strings.Contains(out, "取內文範例：fhl-bible-go commentary --book 41 --chapter 1 --verse 29 --source 3") {
		t.Errorf("example must use first verse-located record, got: %q", out)
	}

	// All whole-book: no example line at all.
	resp.Records = resp.Records[:1]
	resp.RecordCount = 1
	buf.Reset()
	if err := RenderCommentarySearch(&buf, FormatText, NewCommentarySearchPage(resp, 50, 0)); err != nil {
		t.Fatalf("render error: %v", err)
	}
	if strings.Contains(buf.String(), "取內文範例") {
		t.Errorf("all whole-book page must omit example, got: %q", buf.String())
	}

	// JSON keeps the raw zero values.
	buf.Reset()
	if err := RenderCommentarySearch(&buf, FormatJSON, NewCommentarySearchPage(resp, 50, 0)); err != nil {
		t.Fatalf("render error: %v", err)
	}
	if !strings.Contains(buf.String(), `"bchap": 0`) {
		t.Errorf("JSON must keep raw 0 values, got: %q", buf.String())
	}
}
