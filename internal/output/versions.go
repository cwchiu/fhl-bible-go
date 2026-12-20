package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// RenderVersions writes the Bible version list in the requested format.
// Text output groups versions by category in first-appearance order.
func RenderVersions(writer io.Writer, format string, versions []fhl.BibleVersion) error {
	switch format {
	case FormatText:
		return renderVersionsText(writer, versions)
	case FormatJSON:
		enc := json.NewEncoder(writer)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(versions)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func renderVersionsText(writer io.Writer, versions []fhl.BibleVersion) error {
	category := ""
	for _, v := range versions {
		if v.Category != category {
			category = v.Category
			if _, err := fmt.Fprintf(writer, "[%s]\n", category); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(writer, "  %-12s %s\n", v.Code, v.Name); err != nil {
			return err
		}
	}
	return nil
}
