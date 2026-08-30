package output_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
	"github.com/cwchiu/fhl-bible-go/internal/output"
)

func sampleQPResponse() fhl.QPResponse {
	return fhl.QPResponse{
		Status:      "success",
		RecordCount: 2,
		N:           1,
		Records: []fhl.WordRec{
			{
				English:   "Gen",
				Chapter:   1,
				Verse:     10,
				WordIndex: 0,
				Word:      "וַיִּקְרָא אֱלֹהִים",
				Explain:   "上帝稱旱地為「地」",
				ChineseS:  "創",
				ChineseF:  "創世記",
			},
			{
				English:   "Gen",
				Chapter:   1,
				Verse:     10,
				WordIndex: 1,
				Word:      "וַיִּקְרָא",
				StrongNum: "07121",
				WordForm:  "動詞，Qal 敘述式 3 單陽",
				Original:  "קָרָא",
				Explain:   "喊叫、召集、稱呼",
			},
		},
	}
}

func TestRenderWordAnalysisText_Summary(t *testing.T) {
	var buf bytes.Buffer
	if err := output.RenderWordAnalysis(&buf, output.FormatText, sampleQPResponse()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "創世記") {
		t.Errorf("want ChineseF in output, got: %q", out)
	}
	if !strings.Contains(out, "1:10") {
		t.Errorf("want chapter:verse in output, got: %q", out)
	}
	if !strings.Contains(out, "字彙分析") {
		t.Errorf("want '字彙分析' label, got: %q", out)
	}
}

func TestRenderWordAnalysisText_WordEntry(t *testing.T) {
	var buf bytes.Buffer
	output.RenderWordAnalysis(&buf, output.FormatText, sampleQPResponse())
	out := buf.String()

	if !strings.Contains(out, "07121") {
		t.Errorf("want Strong's number in output, got: %q", out)
	}
	if !strings.Contains(out, "喊叫") {
		t.Errorf("want explanation in output, got: %q", out)
	}
}

func TestRenderWordAnalysisText_TrailingNewline(t *testing.T) {
	var buf bytes.Buffer
	output.RenderWordAnalysis(&buf, output.FormatText, sampleQPResponse())
	if !strings.HasSuffix(buf.String(), "\n") {
		t.Errorf("want trailing newline, got: %q", buf.String()[max(0, buf.Len()-10):])
	}
}

func TestRenderWordAnalysisText_Empty(t *testing.T) {
	empty := fhl.QPResponse{Status: "success", RecordCount: 0, Records: []fhl.WordRec{}}
	var buf bytes.Buffer
	if err := output.RenderWordAnalysis(&buf, output.FormatText, empty); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), "無字彙分析") {
		t.Errorf("want empty message, got: %q", buf.String())
	}
}

func TestRenderWordAnalysisJSON_Parseable(t *testing.T) {
	var buf bytes.Buffer
	if err := output.RenderWordAnalysis(&buf, output.FormatJSON, sampleQPResponse()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var parsed fhl.QPResponse
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if parsed.RecordCount != 2 {
		t.Errorf("want 2 records, got %d", parsed.RecordCount)
	}
}

func TestRenderWordAnalysisJSON_TrailingNewline(t *testing.T) {
	var buf bytes.Buffer
	output.RenderWordAnalysis(&buf, output.FormatJSON, sampleQPResponse())
	if !strings.HasSuffix(buf.String(), "\n") {
		t.Errorf("want trailing newline in JSON output")
	}
}

func TestRenderWordAnalysis_UnsupportedFormat(t *testing.T) {
	var buf bytes.Buffer
	if err := output.RenderWordAnalysis(&buf, "xml", sampleQPResponse()); err == nil {
		t.Error("want error for unsupported format, got nil")
	}
}

func TestRenderWordAnalysisText_CRLFNormalization(t *testing.T) {
	resp := fhl.QPResponse{
		Status:      "success",
		RecordCount: 1,
		Records: []fhl.WordRec{
			{
				WordIndex: 0,
				Word:      "line1\r\nline2",
				Explain:   "trans1\r\ntrans2",
				ChineseF:  "創世記",
				Chapter:   1,
				Verse:     1,
			},
		},
	}
	var buf bytes.Buffer
	output.RenderWordAnalysis(&buf, output.FormatText, resp)
	out := buf.String()
	if strings.Contains(out, "\r") {
		t.Errorf("want no carriage returns in output, got: %q", out[:minStr(len(out), 100)])
	}
}

func minStr(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
