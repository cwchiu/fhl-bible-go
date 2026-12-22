package output_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
	"github.com/cwchiu/fhl-bible-go/internal/output"
)

func searchResponse() fhl.SEResponse {
	return fhl.SEResponse{
		Status: "success", Orig: "0", Key: "愛", RecordCount: 2, TotalCount: 5, Offset: 2, Limit: 2, HasMore: true, Truncated: true,
		Records: []fhl.SearchRec{
			{ID: 23210, Chinese: "太", English: "Matt", Chapter: 3, Verse: 17, BibleText: "這是我的愛子"},
			{ID: 23211, Chinese: "太", English: "Matt", Chapter: 3, Verse: 18, BibleText: "測試\n經文"},
		},
	}
}

func TestRenderSearch_Text(t *testing.T) {
	var buf bytes.Buffer
	err := output.RenderSearch(&buf, output.FormatText, fhl.SEQuery{Query: "愛"}, searchResponse())
	if err != nil {
		t.Fatalf("RenderSearch error: %v", err)
	}
	want := "共 5 筆，顯示 3–4\n太 3:17 這是我的愛子\n太 3:18 測試 經文\n"
	if buf.String() != want {
		t.Errorf("got %q, want %q", buf.String(), want)
	}
}

func TestRenderSearch_CountOnly(t *testing.T) {
	var buf bytes.Buffer
	resp := fhl.SEResponse{Status: "success", Orig: "0", Key: "愛", RecordCount: 1234}
	err := output.RenderSearch(&buf, output.FormatText, fhl.SEQuery{Query: "愛", CountOnly: true}, resp)
	if err != nil {
		t.Fatalf("RenderSearch error: %v", err)
	}
	if buf.String() != "1234\n" {
		t.Errorf("got %q, want %q", buf.String(), "1234\n")
	}
}

func TestRenderSearch_IndexOnly(t *testing.T) {
	var buf bytes.Buffer
	err := output.RenderSearch(&buf, output.FormatText, fhl.SEQuery{Query: "愛", IndexOnly: true}, searchResponse())
	if err != nil {
		t.Fatalf("RenderSearch error: %v", err)
	}
	want := "共 5 筆，顯示 3–4\n太 3:17\n太 3:18\n"
	if buf.String() != want {
		t.Errorf("got %q, want %q", buf.String(), want)
	}
}

func TestRenderSearch_JSON(t *testing.T) {
	var buf bytes.Buffer
	err := output.RenderSearch(&buf, output.FormatJSON, fhl.SEQuery{Query: "愛"}, searchResponse())
	if err != nil {
		t.Fatalf("RenderSearch error: %v", err)
	}
	var decoded fhl.SEResponse
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if decoded.RecordCount != 2 || len(decoded.Records) != 2 || decoded.TotalCount != 5 || decoded.Offset != 2 || decoded.Limit != 2 || !decoded.HasMore || !decoded.Truncated {
		t.Errorf("unexpected decoded response: %+v", decoded)
	}
	if !strings.Contains(buf.String(), "這是我的愛子") {
		t.Errorf("JSON must not escape Chinese text: %s", buf.String())
	}
}

func TestRenderSearch_BadFormat(t *testing.T) {
	err := output.RenderSearch(&bytes.Buffer{}, "xml", fhl.SEQuery{Query: "愛"}, searchResponse())
	if err == nil {
		t.Errorf("want error for unsupported format")
	}
}
