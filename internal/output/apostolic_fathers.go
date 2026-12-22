package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// RenderApostolicFathersBooks writes the 17 works to writer.
func RenderApostolicFathersBooks(writer io.Writer, format string, books []fhl.ApostolicFathersBook) error {
	switch format {
	case FormatText:
		for _, b := range books {
			if _, err := fmt.Fprintf(writer, "%3d  %-14s  %s\n", b.ID, b.Engs, b.Name); err != nil {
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

// RenderApostolicFathers writes a validated qaf.php response.
func RenderApostolicFathers(writer io.Writer, format string, response fhl.QAFResponse) error {
	switch format {
	case FormatText:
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
			text := strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(verse.BibleText)
			if _, err := fmt.Fprintf(writer, "%s %d:%d %s\n", verse.Chinese, verse.Chapter, verse.Verse, text); err != nil {
				return err
			}
		}
		return nil
	case FormatJSON:
		return encodeJSON(writer, response)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

// RenderApostolicFathersSearch writes a validated seaf.php response.
// Whole-work introduction records (chap=0, sec=0) are labelled 整卷導論.
func RenderApostolicFathersSearch(writer io.Writer, format string, query fhl.SEAFQuery, response fhl.SEAFResponse) error {
	switch format {
	case FormatText:
		if response.Aggregate != nil {
			return renderAggregateText(writer, response.TotalCount, response.Aggregate)
		}
		if query.CountOnly {
			_, err := fmt.Fprintf(writer, "%d\n", response.RecordCount)
			return err
		}
		if _, err := fmt.Fprintf(writer, "共 %d 筆\n", response.RecordCount); err != nil {
			return err
		}
		for _, rec := range response.Records {
			ref := fmt.Sprintf("%s %d:%d", rec.Chinese, rec.Chapter, rec.Verse)
			if rec.Chapter == 0 && rec.Verse == 0 {
				ref = fmt.Sprintf("%s（整卷導論）", rec.Chinese)
			}
			if query.IndexOnly {
				if _, err := fmt.Fprintln(writer, ref); err != nil {
					return err
				}
				continue
			}
			text := strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(rec.BibleText)
			if _, err := fmt.Fprintf(writer, "%s %s\n", ref, text); err != nil {
				return err
			}
		}
		return nil
	case FormatJSON:
		return encodeJSON(writer, response)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}
