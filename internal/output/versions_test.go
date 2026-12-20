package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

func TestRenderVersions_TextGrouped(t *testing.T) {
	var buf bytes.Buffer
	versions, _ := fhl.FilterVersions("英文")
	if err := RenderVersions(&buf, FormatText, versions); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.HasPrefix(out, "[英文]\n") || !strings.Contains(out, "niv2011") {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestRenderVersions_JSON(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderVersions(&buf, FormatJSON, fhl.KnownVersions[:1]); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"category": "中文譯本"`) {
		t.Errorf("unexpected JSON: %q", buf.String())
	}
}
