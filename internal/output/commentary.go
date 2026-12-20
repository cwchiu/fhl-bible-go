package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// RenderCommentary writes a validated sc.php response to writer in the requested format.
func RenderCommentary(writer io.Writer, format string, response fhl.SCResponse) error {
	switch format {
	case FormatText:
		return renderCommentaryText(writer, response)
	case FormatJSON:
		return renderCommentaryJSON(writer, response)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func renderCommentaryText(writer io.Writer, response fhl.SCResponse) error {
	if len(response.Records) == 0 {
		_, err := fmt.Fprintln(writer, "No commentary found. Try specifying --verse (e.g. --verse 1); --verse 0 queries the whole-chapter section, which may not exist for this chapter.")
		return err
	}
	for i, rec := range response.Records {
		if i > 0 {
			if _, err := fmt.Fprintln(writer); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(writer, "【%s】%s\n", rec.BookName, rec.Title); err != nil {
			return err
		}
		// Normalise Windows-style line endings before printing.
		text := strings.ReplaceAll(rec.ComText, "\r\n", "\n")
		text = strings.TrimRight(text, "\n")
		if _, err := fmt.Fprintln(writer, text); err != nil {
			return err
		}
	}
	return nil
}

func renderCommentaryJSON(writer io.Writer, response fhl.SCResponse) error {
	enc := json.NewEncoder(writer)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(response)
}

// RenderCommentarySources writes a validated sc.php?validbook=1 response
// (the valid commentary source list) in the requested format.
func RenderCommentarySources(writer io.Writer, format string, response fhl.SCValidBookResponse) error {
	switch format {
	case FormatText:
		if len(response.Records) == 0 {
			_, err := fmt.Fprintln(writer, "No commentary sources found.")
			return err
		}
		for _, rec := range response.Records {
			if _, err := fmt.Fprintf(writer, "%d\t%s\n", rec.ID, rec.Name); err != nil {
				return err
			}
		}
		return nil
	case FormatJSON:
		enc := json.NewEncoder(writer)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(response)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}
