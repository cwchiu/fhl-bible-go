package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// DictKeywordPage is the JSON view of a keyword reverse lookup with the
// per-section limit applied.
type DictKeywordPage struct {
	Testament int                      `json:"testament"`
	Keyword   string                   `json:"keyword"`
	Limit     int                      `json:"limit"`
	Sections  []DictKeywordSectionPage `json:"sections"`
}

// DictKeywordSectionPage is one dictionary section with limit applied.
type DictKeywordSectionPage struct {
	Source  string                 `json:"source"`
	Name    string                 `json:"name"`
	Total   int                    `json:"total"`
	Shown   int                    `json:"shown"`
	Entries []fhl.DictKeywordEntry `json:"entries"`
}

// PageDictKeyword applies limit (0 = all) to each section independently.
func PageDictKeyword(response fhl.DictKeywordResponse, limit int) DictKeywordPage {
	page := DictKeywordPage{Testament: response.Testament, Keyword: response.Keyword, Limit: limit}
	for _, section := range response.Sections {
		entries := section.Entries
		if limit > 0 && len(entries) > limit {
			entries = entries[:limit]
		}
		if entries == nil {
			entries = []fhl.DictKeywordEntry{}
		}
		page.Sections = append(page.Sections, DictKeywordSectionPage{
			Source: section.Source, Name: section.Name, Total: section.Total,
			Shown: len(entries), Entries: entries,
		})
	}
	return page
}

// RenderDictKeyword writes a keyword reverse-lookup result. Text mode
// labels each section with its source and shown/total counts; entries
// carry the G/H Strong's prefix for the testament.
func RenderDictKeyword(writer io.Writer, format string, response fhl.DictKeywordResponse, limit int) error {
	page := PageDictKeyword(response, limit)
	switch format {
	case FormatJSON:
		enc := json.NewEncoder(writer)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(page)
	case FormatText:
		prefix := "G"
		if response.Testament == fhl.DictOT {
			prefix = "H"
		}
		for i, section := range page.Sections {
			if i > 0 {
				if _, err := fmt.Fprintln(writer); err != nil {
					return err
				}
			}
			if _, err := fmt.Fprintf(writer, "%s：共 %d 筆，顯示 %d 筆\n", section.Name, section.Total, section.Shown); err != nil {
				return err
			}
			if section.Total == 0 {
				if _, err := fmt.Fprintln(writer, "（查無）"); err != nil {
					return err
				}
				continue
			}
			for _, entry := range section.Entries {
				if _, err := fmt.Fprintf(writer, "  %s%s %s\n", prefix, entry.SN, entry.Summary); err != nil {
					return err
				}
			}
		}
		return nil
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}
