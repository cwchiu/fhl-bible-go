package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

func keywordResponse() fhl.DictKeywordResponse {
	return fhl.DictKeywordResponse{
		Testament: fhl.DictNT, Keyword: "愛",
		Sections: []fhl.DictKeywordSection{
			{Source: "fhl-zh", Name: "信望愛中文新約字典", Total: 2, Entries: []fhl.DictKeywordEntry{
				{SN: "00025", Summary: "25 agapao 珍愛"},
				{SN: "00026", Summary: "26 agape 愛"},
			}},
			{Source: "en", Name: "英文新約字典", Total: 0, Entries: []fhl.DictKeywordEntry{}},
		},
	}
}

func TestRenderDictKeyword_TextLimit(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderDictKeyword(&buf, FormatText, keywordResponse(), 1); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"信望愛中文新約字典：共 2 筆，顯示 1 筆", "G00025", "英文新約字典：共 0 筆", "（查無）"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "G00026") {
		t.Fatalf("limit 1 should hide second entry:\n%s", out)
	}
}

func TestRenderDictKeyword_JSON(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderDictKeyword(&buf, FormatJSON, keywordResponse(), 0); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{`"source": "fhl-zh"`, `"total": 2`, `"shown": 2`, `"sn": "00026"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("json missing %q:\n%s", want, out)
		}
	}
}
