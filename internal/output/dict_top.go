package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// RenderDictTop writes a frequency word list. Text mode labels the
// testament and language; each row shows rank, word, gloss, and count.
func RenderDictTop(writer io.Writer, format string, response fhl.DictTopResponse) error {
	switch format {
	case FormatJSON:
		enc := json.NewEncoder(writer)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(response)
	case FormatText:
		label := "新約希臘文"
		if response.Testament == fhl.DictOT {
			label = "舊約希伯來文"
		}
		if _, err := fmt.Fprintf(writer, "%s高頻單字前 %d：\n", label, len(response.Entries)); err != nil {
			return err
		}
		for _, entry := range response.Entries {
			if _, err := fmt.Fprintf(writer, "  %d. %s %s（出現 %d 次）\n",
				entry.Rank, entry.Word, entry.Gloss, entry.Count); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}
