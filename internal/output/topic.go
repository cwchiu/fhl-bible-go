package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// TopicPage is one client-side page of st.php results. The API returns
// every match at once, so limit/offset slicing happens here. Limit
// echoes the requested limit; 0 means all remaining records.
type TopicPage struct {
	Total   int            `json:"total"`
	Offset  int            `json:"offset"`
	Limit   int            `json:"limit"`
	Records []fhl.TopicRec `json:"record"`
	// Hint is set only for an empty keyword search: it tells the caller
	// the topic may exist in another book (or not at all), so a zero
	// result is not misread as "no such topic".
	Hint string `json:"hint,omitempty"`
}

// pageBounds returns overflow-safe [start, end) slice bounds for
// client-side paging. limit=0 (or negative, defensively) means all
// remaining records; a huge limit such as math.MaxInt with offset>=1
// must not wrap start+limit negative (issue #55).
func pageBounds(total, limit, offset int) (start, end int) {
	start = min(max(offset, 0), total)
	end = total
	if limit > 0 && limit < total-start {
		end = start + limit
	}
	return start, end
}

// NewTopicPage slices response records by limit/offset. With indexOnly
// the outline text is stripped so only id/topic/book remain. Callers
// validate limit/offset beforehand, but the slicing itself is
// overflow-safe for any values.
func NewTopicPage(response fhl.STResponse, query fhl.STQuery, limit, offset int, indexOnly bool) TopicPage {
	start, end := pageBounds(len(response.Records), limit, offset)
	records := make([]fhl.TopicRec, 0, end-start)
	for _, rec := range response.Records[start:end] {
		if indexOnly {
			rec.Text = ""
		}
		records = append(records, rec)
	}
	page := TopicPage{
		Total:   response.RecordCount,
		Offset:  offset,
		Limit:   limit,
		Records: records,
	}
	if query.Keyword != "" && response.RecordCount == 0 {
		if query.Book == fhl.TopicAll {
			page.Hint = "四本主題索引（Torrey/Nave 中英）皆無此詞條；主題索引可能未收錄此主題，可改用 search 查經文或換主題名再試。"
		} else {
			page.Hint = "目前只查了 " + fhl.TopicBookName(query.Book) + "；專題可能在其他書（例如 Nave 中譯），請改查 book=all，或試英文主題名。"
		}
	}
	return page
}

// RenderTopic writes one page of st.php results. With countOnly only the
// total is printed (text) or returned as {"total": N} (JSON). With
// indexOnly, text output lists id/topic/book without the outline text.
func RenderTopic(writer io.Writer, format string, page TopicPage, indexOnly, countOnly bool) error {
	switch format {
	case FormatText:
		return renderTopicText(writer, page, indexOnly, countOnly)
	case FormatJSON:
		enc := json.NewEncoder(writer)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		if countOnly {
			out := map[string]any{"total": page.Total}
			if page.Hint != "" {
				out["hint"] = page.Hint
			}
			return enc.Encode(out)
		}
		return enc.Encode(page)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func renderTopicText(w io.Writer, page TopicPage, indexOnly, countOnly bool) error {
	if countOnly {
		_, err := fmt.Fprintf(w, "%d\n", page.Total)
		return err
	}
	from, to := 0, 0
	if len(page.Records) > 0 {
		from = page.Offset + 1
		to = page.Offset + len(page.Records)
	}
	if _, err := fmt.Fprintf(w, "共 %d 筆，顯示 %d–%d\n", page.Total, from, to); err != nil {
		return err
	}
	if page.Hint != "" {
		if _, err := fmt.Fprintf(w, "提示：%s\n", page.Hint); err != nil {
			return err
		}
	}
	for _, rec := range page.Records {
		if _, err := fmt.Fprintf(w, "%s %s [%s]\n", rec.ID, rec.Topic, fhl.TopicBookName(rec.Book)); err != nil {
			return err
		}
		if indexOnly || strings.TrimSpace(rec.Text) == "" {
			continue
		}
		if _, err := fmt.Fprintln(w, strings.TrimRight(rec.Text, "\r\n")); err != nil {
			return err
		}
	}
	return nil
}
