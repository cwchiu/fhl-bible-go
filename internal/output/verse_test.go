package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

func singleVerseResponse() fhl.QBResponse {
	vName := "\u65b0\u6a19\u6e96\u4fee\u8a02\u7248"
	return fhl.QBResponse{
		Status:      "success",
		RecordCount: 1,
		VersionName: &vName,
		Version:     "nstrunv",
		Records: []fhl.Verse{{
			Book: 1, English: "Gen", Chinese: "\u5275",
			Chapter: 1, Verse: 1, BibleText: "\u8d77\u521d\uff0c\u795e\u5275\u9020\u5929\u5730\u3002",
		}},
	}
}

func TestRenderText_SingleVerse(t *testing.T) {
	var buf bytes.Buffer
	if err := Render(&buf, FormatText, singleVerseResponse()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "創 1") {
		t.Errorf("want chapter header, got: %q", out)
	}
	if !strings.Contains(out, "起初，神創造天地。") {
		t.Errorf("want bible text, got: %q", out)
	}
	if !strings.HasSuffix(out, "\n") {
		t.Errorf("want trailing newline, got: %q", out)
	}
}

func TestRenderText_UsesVersionName(t *testing.T) {
	var buf bytes.Buffer
	Render(&buf, FormatText, singleVerseResponse())
	if !strings.Contains(buf.String(), "新標準修訂版") {
		t.Errorf("want v_name in header, got: %q", buf.String())
	}
}

func TestRenderText_FallsBackToVersion(t *testing.T) {
	resp := singleVerseResponse()
	resp.VersionName = nil
	var buf bytes.Buffer
	Render(&buf, FormatText, resp)
	if !strings.Contains(buf.String(), "nstrunv") {
		t.Errorf("want version code when v_name nil, got: %q", buf.String())
	}
}

func TestRenderText_EmptyResult(t *testing.T) {
	resp := fhl.QBResponse{Status: "success", RecordCount: 0, Version: "nstrunv"}
	var buf bytes.Buffer
	if err := Render(&buf, FormatText, resp); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), "No verses found") {
		t.Errorf("want no-verse message, got: %q", buf.String())
	}
}

func TestRenderJSON_ValidJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := Render(&buf, FormatJSON, singleVerseResponse()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var parsed fhl.QBResponse
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, buf.String())
	}
	if len(parsed.Records) != 1 {
		t.Errorf("want 1 record in JSON output, got %d", len(parsed.Records))
	}
}

func TestRenderJSON_TrailingNewline(t *testing.T) {
	var buf bytes.Buffer
	Render(&buf, FormatJSON, singleVerseResponse())
	if !strings.HasSuffix(buf.String(), "\n") {
		t.Errorf("want trailing newline in JSON output")
	}
}

func TestRender_UnsupportedFormat(t *testing.T) {
	var buf bytes.Buffer
	err := Render(&buf, "xml", singleVerseResponse())
	if err == nil {
		t.Error("want error for unsupported format, got nil")
	}
}
