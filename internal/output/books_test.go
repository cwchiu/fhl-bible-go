package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

func TestRenderBooksText_AllBooks(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderBooks(&buf, FormatText, fhl.AllBooks); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	// First and last lines must appear.
	if !strings.Contains(out, "Gen") {
		t.Errorf("want Gen in output, got: %q", out[:min(len(out), 200)])
	}
	if !strings.Contains(out, "Rev") {
		t.Errorf("want Rev in output, got last 200 chars: %q", out[max(0, len(out)-200):])
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 66 {
		t.Errorf("want 66 lines, got %d", len(lines))
	}
}

func TestRenderBooksText_Format(t *testing.T) {
	books := []fhl.Book{{ID: 1, Engs: "Gen", Chinese: "創", English: "Genesis"}}
	var buf bytes.Buffer
	RenderBooks(&buf, FormatText, books)
	line := buf.String()
	if !strings.Contains(line, "1") || !strings.Contains(line, "Gen") ||
		!strings.Contains(line, "創") || !strings.Contains(line, "Genesis") {
		t.Errorf("want all fields in line, got: %q", line)
	}
	if !strings.HasSuffix(line, "\n") {
		t.Errorf("want trailing newline, got: %q", line)
	}
}

func TestRenderBooksJSON_ValidJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderBooks(&buf, FormatJSON, fhl.AllBooks); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var parsed []fhl.Book
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if len(parsed) != 66 {
		t.Errorf("want 66 items in JSON array, got %d", len(parsed))
	}
}

func TestRenderBooksJSON_TrailingNewline(t *testing.T) {
	var buf bytes.Buffer
	RenderBooks(&buf, FormatJSON, fhl.AllBooks)
	if !strings.HasSuffix(buf.String(), "\n") {
		t.Errorf("want trailing newline in JSON output")
	}
}

func TestRenderBooks_UnsupportedFormat(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderBooks(&buf, "csv", fhl.AllBooks); err == nil {
		t.Error("want error for unsupported format, got nil")
	}
}

func min(a, b int) int {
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
