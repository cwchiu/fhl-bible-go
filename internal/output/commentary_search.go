package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// CommentarySearchPage is one client-side page of ssc.php results. The API
// returns every match at once, so limit/offset slicing happens here.
// Limit echoes the requested limit; 0 means all remaining records.
type CommentarySearchPage struct {
	Total   int                       `json:"total"`
	Offset  int                       `json:"offset"`
	Limit   int                       `json:"limit"`
	Records []fhl.CommentarySearchRec `json:"record"`
}

// NewCommentarySearchPage slices response records by limit/offset.
// Callers validate limit (0-500) and offset (>= 0) beforehand.
func NewCommentarySearchPage(response fhl.SSCResponse, limit, offset int) CommentarySearchPage {
	start, end := pageBounds(len(response.Records), limit, offset)
	records := response.Records[start:end]
	if records == nil {
		records = []fhl.CommentarySearchRec{}
	}
	return CommentarySearchPage{
		Total:   response.RecordCount,
		Offset:  offset,
		Limit:   limit,
		Records: records,
	}
}

// RenderCommentarySearch writes one page of ssc.php results. Text output
// ends with an example commentary command for fetching the full text of
// the first result; JSON output omits the example.
func RenderCommentarySearch(writer io.Writer, format string, page CommentarySearchPage) error {
	switch format {
	case FormatText:
		return renderCommentarySearchText(writer, page)
	case FormatJSON:
		enc := json.NewEncoder(writer)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(page)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func renderCommentarySearchText(w io.Writer, page CommentarySearchPage) error {
	from, to := 0, 0
	if len(page.Records) > 0 {
		from = page.Offset + 1
		to = page.Offset + len(page.Records)
	}
	if _, err := fmt.Fprintf(w, "共 %d 筆，顯示 %d–%d\n", page.Total, from, to); err != nil {
		return err
	}
	for _, rec := range page.Records {
		title := rec.Title
		if rec.WholeBook() {
			// 0:0 records are whole-book introductions; the raw title
			// would read as chapter 0 verse 0, so label them instead.
			name := rec.ChineseF
			if name == "" {
				name = rec.Engs
			}
			title = name + "（整卷導論）"
		}
		if _, err := fmt.Fprintf(w, "%s [%s]\n", title, rec.BookName); err != nil {
			return err
		}
	}
	// Example command uses the first verse-located record; whole-book
	// (0:0) records are skipped so the example never suggests --verse 0.
	// If every record is whole-book, no example is printed.
	for _, first := range page.Records {
		if first.WholeBook() {
			continue
		}
		// Only a known book abbreviation may enter the shell example;
		// an unrecognized upstream engs value is never echoed into a
		// copy-paste command (issue #55).
		found, ok := fhl.BookByEngs(first.Engs)
		if !ok {
			continue
		}
		book := strconv.Itoa(found.ID)
		_, err := fmt.Fprintf(w, "取內文範例：fhl-bible-go commentary --book %s --chapter %d --verse %d --source %d\n",
			book, first.BeginChapter, first.BeginVerse, first.Tag)
		if err != nil {
			return err
		}
		break
	}
	return nil
}
