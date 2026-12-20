package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// RenderDict writes a validated sd.php response to writer in the requested
// format. An empty result renders a "not found" message in text mode.
func RenderDict(writer io.Writer, format string, response fhl.SDResponse) error {
	switch format {
	case FormatText:
		return renderDictText(writer, response)
	case FormatJSON:
		return renderDictJSON(writer, response)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func renderDictText(w io.Writer, response fhl.SDResponse) error {
	if len(response.Records) == 0 {
		_, err := fmt.Fprintln(w, "（查無此原文編號的字典資料）")
		return err
	}
	for i, rec := range response.Records {
		if i > 0 {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		header := rec.Original
		if header == "" {
			header = rec.SN
		}
		if _, err := fmt.Fprintf(w, "%s（SNG%s）\n", header, rec.SN); err != nil {
			return err
		}
		if rec.DicText != "" {
			if _, err := fmt.Fprintln(w, normalizeNewlines(rec.DicText)); err != nil {
				return err
			}
		}
		if rec.EDicText != "" {
			if _, err := fmt.Fprintln(w, normalizeNewlines(rec.EDicText)); err != nil {
				return err
			}
		}
		if len(rec.SameWords) > 0 {
			if _, err := fmt.Fprintln(w, "同源字："); err != nil {
				return err
			}
			for _, same := range rec.SameWords {
				line := fmt.Sprintf("  %s（SNG%s）", same.Word, same.CSN)
				if same.CCount != "" {
					line += fmt.Sprintf(" 出現 %s 次", same.CCount)
				}
				if same.Explain != "" {
					line += "：" + normalizeNewlines(same.Explain)
				}
				if _, err := fmt.Fprintln(w, line); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// normalizeNewlines converts CRLF/CR to LF and trims trailing newlines.
func normalizeNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.TrimRight(s, "\n")
}

func renderDictJSON(writer io.Writer, response fhl.SDResponse) error {
	enc := json.NewEncoder(writer)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(response)
}
