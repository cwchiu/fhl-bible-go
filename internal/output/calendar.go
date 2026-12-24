package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// CalendarResult is the JSON envelope for calendar output.
type CalendarResult struct {
	Source string              `json:"source"`
	Note   string              `json:"note"`
	Months []fhl.CalendarMonth `json:"months,omitempty"`
	Feasts []fhl.CalendarFeast `json:"feasts,omitempty"`
}

// RenderCalendar writes months/feasts in text or JSON.
func RenderCalendar(writer io.Writer, format string, months []fhl.CalendarMonth, feasts []fhl.CalendarFeast) error {
	switch format {
	case FormatJSON:
		enc := json.NewEncoder(writer)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(CalendarResult{Source: fhl.CalendarSource, Note: fhl.CalendarNote, Months: months, Feasts: feasts})
	case FormatText:
		for _, m := range months {
			alias := ""
			if len(m.AliasesZh) > 0 {
				alias = "（" + strings.Join(m.AliasesZh, "、") + "）"
			}
			if _, err := fmt.Fprintf(writer, "%d. %s%s %s，約略公曆%s\n", m.Number, m.NameZh, alias, m.NameEn, m.ApproxGregorian); err != nil {
				return err
			}
			if len(m.Feasts) > 0 {
				fmt.Fprintf(writer, "   節期：%s\n", strings.Join(m.Feasts, "、"))
			}
			fmt.Fprintf(writer, "   經文：%s\n", strings.Join(m.Refs, "；"))
		}
		for _, f := range feasts {
			if _, err := fmt.Fprintf(writer, "%s %s：%s\n   經文：%s\n", f.NameZh, f.NameEn, f.DateZh, strings.Join(f.Refs, "；")); err != nil {
				return err
			}
		}
		_, err := fmt.Fprintf(writer, "來源：%s\n%s\n", fhl.CalendarSource, fhl.CalendarNote)
		return err
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}
