package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// RenderBooks writes the complete Bible book list to writer in the requested format.
func RenderBooks(writer io.Writer, format string, books []fhl.Book) error {
	switch format {
	case FormatText:
		return renderBooksText(writer, books)
	case FormatJSON:
		return renderBooksJSON(writer, books)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func renderBooksText(writer io.Writer, books []fhl.Book) error {
	for _, b := range books {
		if _, err := fmt.Fprintf(writer, "%2d  %-4s  %-6s  %s\n", b.ID, b.Engs, b.Chinese, b.English); err != nil {
			return err
		}
	}
	return nil
}

func renderBooksJSON(writer io.Writer, books []fhl.Book) error {
	enc := json.NewEncoder(writer)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(books)
}
