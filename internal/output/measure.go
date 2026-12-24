package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// RenderMeasure writes one conversion result in the requested format.
func RenderMeasure(writer io.Writer, format string, result fhl.MeasureResult) error {
	switch format {
	case FormatText:
		if _, err := fmt.Fprintf(writer, "%s %s（%s）=（%s %s）\n", formatMeasureValue(result.Value), result.NameZH, result.Unit, result.CategoryZH, result.Category); err != nil {
			return err
		}
		for _, c := range result.Conversions {
			if _, err := fmt.Fprintf(writer, "  %-20s %-12s %s\n", c.Unit, c.NameZH, formatMeasureValue(c.Value)); err != nil {
				return err
			}
		}
		if len(result.SourceRefs) > 0 {
			if _, err := fmt.Fprintf(writer, "出處經文：%s\n", strings.Join(result.SourceRefs, "、")); err != nil {
				return err
			}
		}
		_, err := fmt.Fprintf(writer, "來源：%s\n", result.Source)
		return err
	case FormatJSON:
		enc := json.NewEncoder(writer)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(result)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

// RenderMeasureList writes every category and unit, for measure --list.
func RenderMeasureList(writer io.Writer, format string, categories []fhl.MeasureCategory) error {
	switch format {
	case FormatText:
		for _, c := range categories {
			if _, err := fmt.Fprintf(writer, "[%s %s]\n", c.Name, c.NameZH); err != nil {
				return err
			}
			for _, u := range c.Units {
				if _, err := fmt.Fprintf(writer, "  %-20s %s\n", u.Slug, u.NameZH); err != nil {
					return err
				}
			}
		}
		return nil
	case FormatJSON:
		enc := json.NewEncoder(writer)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(categories)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func formatMeasureValue(v float64) string {
	return strconv.FormatFloat(v, 'g', 10, 64)
}
