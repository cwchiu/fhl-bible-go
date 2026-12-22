package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// RenderApocryphaBooks writes the 15 apocrypha books to writer in the
// requested format.
func RenderApocryphaBooks(writer io.Writer, format string, books []fhl.ApocryphaBook) error {
	switch format {
	case FormatText:
		for _, b := range books {
			if _, err := fmt.Fprintf(writer, "%3d  %-8s  %s  %s\n", b.ID, b.Engs, b.Chinese, b.Name); err != nil {
				return err
			}
		}
		return nil
	case FormatJSON:
		return encodeJSON(writer, books)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

// RenderApocrypha writes a validated qsub.php response to writer in the
// requested format.
func RenderApocrypha(writer io.Writer, format string, response fhl.QSubResponse) error {
	switch format {
	case FormatText:
		return renderApocryphaText(writer, response)
	case FormatJSON:
		return encodeJSON(writer, response)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func renderApocryphaText(w io.Writer, response fhl.QSubResponse) error {
	if len(response.Records) == 0 {
		_, err := fmt.Fprintln(w, "No verses found.")
		return err
	}
	first := response.Records[0]
	version := response.Version
	if response.VersionName != nil && *response.VersionName != "" {
		version = *response.VersionName
	}
	if _, err := fmt.Fprintf(w, "%s %d (%s)\n", first.Chinese, first.Chapter, version); err != nil {
		return err
	}
	for _, verse := range response.Records {
		text := strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(verse.BibleText)
		if _, err := fmt.Fprintf(w, "%s %d:%d %s\n", verse.Chinese, verse.Chapter, verse.Verse, text); err != nil {
			return err
		}
	}
	return nil
}

// RenderApocryphaSearch writes a validated sesub.php response to writer in
// the requested format. The query determines count-only and index-only
// rendering.
func RenderApocryphaSearch(writer io.Writer, format string, query fhl.SESubQuery, response fhl.SESubResponse) error {
	switch format {
	case FormatText:
		return renderApocryphaSearchText(writer, query, response)
	case FormatJSON:
		return encodeJSON(writer, response)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func renderApocryphaSearchText(w io.Writer, query fhl.SESubQuery, response fhl.SESubResponse) error {
	if response.Aggregate != nil {
		return renderAggregateText(w, response.TotalCount, response.Aggregate)
	}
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

func encodeJSON(writer io.Writer, value any) error {
	enc := json.NewEncoder(writer)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(value)
}
