package output_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
	"github.com/cwchiu/fhl-bible-go/internal/output"
)

func sampleSCResponse() fhl.SCResponse {
	return fhl.SCResponse{
		Status:      "success",
		RecordCount: 1,
		Records: []fhl.CommentaryRec{
			{
				Title:    "創世記 1章9節 到 1章13節",
				BookName: "信望愛站註釋",
				ComText:  "第一段落\r\n第二段落",
			},
		},
	}
}

func TestRenderCommentary_Text_SingleRecord(t *testing.T) {
	var buf bytes.Buffer
	if err := output.RenderCommentary(&buf, output.FormatText, sampleSCResponse()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, "信望愛站註釋") {
		t.Errorf("want book_name in output, got: %q", got)
	}
	if !strings.Contains(got, "創世記 1章9節 到 1章13節") {
		t.Errorf("want title in output, got: %q", got)
	}
	if !strings.Contains(got, "第一段落") || !strings.Contains(got, "第二段落") {
		t.Errorf("want commentary text in output, got: %q", got)
	}
	if !strings.HasSuffix(got, "\n") {
		t.Errorf("want trailing newline, got: %q", got)
	}
}

func TestRenderCommentary_Text_Empty(t *testing.T) {
	var buf bytes.Buffer
	empty := fhl.SCResponse{Status: "success", RecordCount: 0, Records: []fhl.CommentaryRec{}}
	if err := output.RenderCommentary(&buf, output.FormatText, empty); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), "No commentary found") || !strings.Contains(buf.String(), "--verse 1") {
		t.Errorf("want no-result message, got: %q", buf.String())
	}
}

func TestRenderCommentary_JSON_Parseable(t *testing.T) {
	var buf bytes.Buffer
	if err := output.RenderCommentary(&buf, output.FormatJSON, sampleSCResponse()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var v any
	if err := json.Unmarshal(buf.Bytes(), &v); err != nil {
		t.Errorf("JSON output is not parseable: %v\nOutput: %q", err, buf.String())
	}
	if !strings.HasSuffix(buf.String(), "\n") {
		t.Errorf("want trailing newline in JSON output")
	}
}

func TestRenderCommentary_UnknownFormat(t *testing.T) {
	var buf bytes.Buffer
	if err := output.RenderCommentary(&buf, "csv", sampleSCResponse()); err == nil {
		t.Error("want error for unsupported format")
	}
}

func TestRenderCommentary_Text_MultipleRecords(t *testing.T) {
	resp := fhl.SCResponse{
		Status:      "success",
		RecordCount: 2,
		Records: []fhl.CommentaryRec{
			{Title: "標題一", BookName: "來源A", ComText: "內容一"},
			{Title: "標題二", BookName: "來源B", ComText: "內容二"},
		},
	}
	var buf bytes.Buffer
	if err := output.RenderCommentary(&buf, output.FormatText, resp); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, "標題一") || !strings.Contains(got, "標題二") {
		t.Errorf("want both titles in output, got: %q", got)
	}
}

func TestRenderCommentarySources(t *testing.T) {
	resp := fhl.SCValidBookResponse{
		Status:      "success",
		RecordCount: 2,
		Records: []fhl.CommentarySource{
			{ID: 3, Name: "信望愛站註釋"},
			{ID: 4, Name: "串珠"},
		},
	}
	var buf bytes.Buffer
	if err := output.RenderCommentarySources(&buf, output.FormatText, resp); err != nil {
		t.Fatalf("RenderCommentarySources: %v", err)
	}
	if !strings.Contains(buf.String(), "4\t串珠") {
		t.Errorf("want id/name list, got: %q", buf.String())
	}

	buf.Reset()
	if err := output.RenderCommentarySources(&buf, output.FormatJSON, resp); err != nil {
		t.Fatalf("RenderCommentarySources JSON: %v", err)
	}
	if !strings.Contains(buf.String(), `"name": "串珠"`) {
		t.Errorf("want JSON source list, got: %q", buf.String())
	}

	if err := output.RenderCommentarySources(&bytes.Buffer{}, "yaml", resp); err == nil {
		t.Error("want error for unsupported format")
	}
}
