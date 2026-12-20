package fhl

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const sscEndpoint = "https://bible.fhl.net/json/ssc.php"

// DefaultCommentarySearchSource is the commentary source searched when the
// user does not pick one: 3 = 信望愛站註釋. The ssc.php API silently
// defaults to the same source; we send it explicitly so the behavior is
// visible in help text and requests.
const DefaultCommentarySearchSource = 3

// SSCQuery contains the supported ssc.php request parameters. The API has
// no limit/offset parameters; callers page through the full result set.
type SSCQuery struct {
	Sources    []int  // commentary source IDs (ssc.php book param, e.g. 3)
	Query      string // keyword searched in commentary text
	Simplified bool   // false=traditional (gb=0), true=simplified (gb=1)
}

// SSCResponse is the successful response from FHL ssc.php. Records carry
// only the location of each match, not the commentary text itself. When
// nothing matches, record_count is 0 and the record field is absent.
type SSCResponse struct {
	Status      string                `json:"status"`
	RecordCount int                   `json:"record_count"`
	Records     []CommentarySearchRec `json:"record,omitempty"`
}

// CommentarySearchRec is one ssc.php match location. There is no bid field
// despite the documentation; identify the book by Engs. ChineseF is the
// full Chinese book name and arrives with trailing spaces (trimmed by the
// client).
type CommentarySearchRec struct {
	Title        string `json:"title"`
	Tag          int    `json:"tag"` // commentary source ID
	BookName     string `json:"book_name"`
	ChineseF     string `json:"chinesef"`
	Engs         string `json:"engs"`
	BeginChapter int    `json:"bchap"`
	BeginVerse   int    `json:"bsec"`
	EndChapter   int    `json:"echap"`
	EndVerse     int    `json:"esec"`
}

// WholeBook reports whether the record locates a whole-book introduction
// rather than a verse range: ssc.php returns bchap/bsec/echap/esec all 0
// for book introductions (e.g. 啟示錄 0:0-0:0 for keyword 敬畏).
func (r CommentarySearchRec) WholeBook() bool {
	return r.BeginChapter == 0 && r.BeginVerse == 0 && r.EndChapter == 0 && r.EndVerse == 0
}

// Validate verifies that the query can be safely sent to ssc.php.
func (q SSCQuery) Validate() error {
	if strings.TrimSpace(q.Query) == "" || strings.TrimSpace(q.Query) != q.Query {
		return fmt.Errorf("%w: query must be non-empty and contain no surrounding whitespace", ErrInvalidCommentarySearchQuery)
	}
	if len(q.Sources) == 0 {
		return fmt.Errorf("%w: at least one commentary source ID is required", ErrInvalidCommentarySearchQuery)
	}
	seen := make(map[int]bool, len(q.Sources))
	for _, source := range q.Sources {
		if source < 1 {
			return fmt.Errorf("%w: source IDs must be positive", ErrInvalidCommentarySearchQuery)
		}
		if seen[source] {
			return fmt.Errorf("%w: duplicate source ID %d", ErrInvalidCommentarySearchQuery, source)
		}
		seen[source] = true
	}
	return nil
}

// URL builds the ssc.php URL for the query.
func (q SSCQuery) URL() (*url.URL, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(sscEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse FHL ssc endpoint: %w", err)
	}
	return q.urlForEndpoint(endpoint), nil
}

func (q SSCQuery) urlForEndpoint(endpoint *url.URL) *url.URL {
	u := *endpoint
	values := u.Query()
	ids := make([]string, len(q.Sources))
	for i, source := range q.Sources {
		ids[i] = strconv.Itoa(source)
	}
	values.Set("book", strings.Join(ids, ","))
	values.Set("key", q.Query)
	values.Set("gb", boolParameter(q.Simplified))
	u.RawQuery = values.Encode()
	return &u
}

// ValidateSSCResponse verifies the ssc.php success contract. A keyword
// matching more than 500 records fails with
// {"status":"Fail:record count > 500"} and no record_count; that maps to
// ErrCommentarySearchTooMany so callers can show a friendly message.
func ValidateSSCResponse(response SSCResponse) error {
	if response.Status != "success" {
		if strings.Contains(response.Status, "record count > 500") {
			return fmt.Errorf("%w: 關鍵字命中超過 500 筆，範圍太廣；請加長關鍵字或指定 --source 縮小範圍", ErrCommentarySearchTooMany)
		}
		return fmt.Errorf("%w: got %q", ErrAPIStatus, response.Status)
	}
	if response.RecordCount < 0 || response.RecordCount != len(response.Records) {
		return fmt.Errorf("%w: record_count %d does not match %d records",
			ErrInvalidSSCResponse, response.RecordCount, len(response.Records))
	}
	for i, rec := range response.Records {
		if rec.Title == "" || rec.BookName == "" || rec.Engs == "" {
			return fmt.Errorf("%w: record %d: title/book_name/engs is empty", ErrInvalidSSCResponse, i)
		}
		// All-zero references are whole-book introductions and legal;
		// partially zero or negative values are malformed.
		if !rec.WholeBook() && (rec.BeginChapter < 1 || rec.BeginVerse < 1 || rec.EndChapter < 1 || rec.EndVerse < 1) {
			return fmt.Errorf("%w: record %d: invalid reference %s %d:%d-%d:%d",
				ErrInvalidSSCResponse, i, rec.Engs, rec.BeginChapter, rec.BeginVerse, rec.EndChapter, rec.EndVerse)
		}
	}
	return nil
}
