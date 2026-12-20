package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// RenderSearch writes a validated se.php response to writer in the requested
// format. The query determines count-only and index-only rendering.
func RenderSearch(writer io.Writer, format string, query fhl.SEQuery, response fhl.SEResponse) error {
	switch format {
	case FormatText:
		return renderSearchText(writer, query, response)
	case FormatJSON:
		return renderSearchJSON(writer, response)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func renderSearchText(w io.Writer, query fhl.SEQuery, response fhl.SEResponse) error {
	if query.CountOnly {
		_, err := fmt.Fprintf(w, "%d\n", response.RecordCount)
		return err
	}
	if _, err := fmt.Fprintf(w, "共 %d 筆\n", response.RecordCount); err != nil {
		return err
	}
	for _, rec := range response.Records {
		if query.IndexOnly {
			if _, err := fmt.Fprintf(w, "%s %d:%d\n", rec.Chinese, rec.Chapter, rec.Verse); err != nil {
				return err
			}
			continue
		}
		text := strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(rec.BibleText)
		if _, err := fmt.Fprintf(w, "%s %d:%d %s\n", rec.Chinese, rec.Chapter, rec.Verse, text); err != nil {
			return err
		}
	}
	return nil
}

func renderSearchJSON(w io.Writer, response fhl.SEResponse) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(response)
}
