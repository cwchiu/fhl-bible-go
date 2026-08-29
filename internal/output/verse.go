package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

const (
	FormatText = "text"
	FormatJSON = "json"
)

// Render writes a validated qb.php response to writer in the requested format.
func Render(writer io.Writer, format string, response fhl.QBResponse) error {
	switch format {
	case FormatText:
		return renderText(writer, response)
	case FormatJSON:
		return renderJSON(writer, response)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func renderText(writer io.Writer, response fhl.QBResponse) error {
	if len(response.Records) == 0 {
		_, err := fmt.Fprintln(writer, "No verses found.")
		return err
	}
	first := response.Records[0]
	version := response.Version
	if response.VersionName != nil && *response.VersionName != "" {
		version = *response.VersionName
	}
	if _, err := fmt.Fprintf(writer, "%s %d (%s)\n", first.Chinese, first.Chapter, version); err != nil {
		return err
	}
	for _, verse := range response.Records {
		if _, err := fmt.Fprintf(writer, "%s %d:%d %s\n", verse.Chinese, verse.Chapter, verse.Verse, verse.BibleText); err != nil {
			return err
		}
	}
	return nil
}

func renderJSON(writer io.Writer, response fhl.QBResponse) error {
	enc := json.NewEncoder(writer)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(response)
}
