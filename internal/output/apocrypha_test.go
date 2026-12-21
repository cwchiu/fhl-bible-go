package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

func TestRenderApocryphaBooks(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderApocryphaBooks(&buf, FormatText, fhl.ApocryphaBooks); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 15 {
		t.Errorf("want 15 lines, got %d: %q", len(lines), out)
	}
	for _, want := range []string{"101", "1Mc", "馬一", "瑪喀比傳上卷", "115", "Re", "斯補", "以斯帖補編"} {
		if !strings.Contains(out, want) {
			t.Errorf("books output missing %q: %q", want, out)
		}
	}

	buf.Reset()
	if err := RenderApocryphaBooks(&buf, FormatJSON, fhl.ApocryphaBooks); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var parsed []fhl.ApocryphaBook
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if len(parsed) != 15 || parsed[0].ID != 101 || parsed[14].Engs != "Re" {
		t.Errorf("unexpected JSON books: %+v", parsed)
	}
	if err := RenderApocryphaBooks(&buf, "csv", fhl.ApocryphaBooks); err == nil {
		t.Error("want error for unsupported format, got nil")
	}
}

func TestRenderApocrypha(t *testing.T) {
	name := "次經"
	response := fhl.QSubResponse{
		Status: "success", RecordCount: 1, VersionName: &name, Version: "c1933",
		Records: []fhl.ApocryphaVerse{
			{English: "1Mc", Chinese: "馬一", Chapter: 1, Verse: 1, BibleText: "亞歷山大之後"},
		},
	}
	var buf bytes.Buffer
	if err := RenderApocrypha(&buf, FormatText, response); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), "馬一 1 (次經)") ||
		!strings.Contains(buf.String(), "馬一 1:1 亞歷山大之後") {
		t.Errorf("unexpected text output: %q", buf.String())
	}

	buf.Reset()
	if err := RenderApocrypha(&buf, FormatJSON, response); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), `"chineses": "馬一"`) {
		t.Errorf("unexpected JSON output: %q", buf.String())
	}
}

func TestRenderApocryphaSearch(t *testing.T) {
	response := fhl.SESubResponse{
		Status: "success", RecordCount: 1,
		Records: []fhl.SearchRec{
			{ID: 1, Chinese: "馬一", English: "1Mc", Chapter: 1, Verse: 1, BibleText: "敬畏耶和華"},
		},
	}
	var buf bytes.Buffer
	if err := RenderApocryphaSearch(&buf, FormatText, fhl.SESubQuery{Query: "敬畏"}, response); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), "共 1 筆") ||
		!strings.Contains(buf.String(), "馬一 1:1 敬畏耶和華") {
		t.Errorf("unexpected text output: %q", buf.String())
	}

	buf.Reset()
	if err := RenderApocryphaSearch(&buf, FormatText,
		fhl.SESubQuery{Query: "敬畏", IndexOnly: true}, response); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(buf.String(), "敬畏耶和華") || !strings.Contains(buf.String(), "馬一 1:1") {
		t.Errorf("index-only must omit text: %q", buf.String())
	}

	buf.Reset()
	count := fhl.SESubResponse{Status: "success", RecordCount: 7}
	if err := RenderApocryphaSearch(&buf, FormatText,
		fhl.SESubQuery{Query: "敬畏", CountOnly: true}, count); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if buf.String() != "7\n" {
		t.Errorf("count-only output = %q, want 7", buf.String())
	}

	buf.Reset()
	if err := RenderApocryphaSearch(&buf, FormatJSON, fhl.SESubQuery{Query: "敬畏"}, response); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), `"record_count": 1`) {
		t.Errorf("unexpected JSON output: %q", buf.String())
	}
}
