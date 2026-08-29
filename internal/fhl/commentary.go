package fhl

import (
	"fmt"
	"net/url"
	"strconv"
)

const scEndpoint = "https://bible.fhl.net/json/sc.php"

// SCQuery contains the supported sc.php request parameters.
type SCQuery struct {
	Book       int  // 1-66; resolved to Engs internally
	Chapter    int  // positive
	Verse      int  // 0 = whole chapter section; positive = specific verse
	Simplified bool // false=traditional (gb=0), true=simplified (gb=1)
}

// SCResponse is the documented successful response from FHL sc.php.
type SCResponse struct {
	Status      string          `json:"status"`
	RecordCount int             `json:"record_count"`
	Previous    *SCNavRef       `json:"prev"`
	Next        *SCNavRef       `json:"next"`
	Records     []CommentaryRec `json:"record"`
}

// CommentaryRec is one commentary entry from an sc.php response.
type CommentaryRec struct {
	Title    string `json:"title"`
	BookName string `json:"book_name"`
	ComText  string `json:"com_text"`
}

// SCNavRef is the navigation reference embedded in sc.php prev/next.
// The "book" field in FHL responses is always an empty string; only
// engs, chap, and sec are reliable.
type SCNavRef struct {
	Book    string `json:"book"`
	English string `json:"engs"`
	Chapter int    `json:"chap"`
	Verse   int    `json:"sec"`
}

// Validate verifies that the query can be safely sent to sc.php.
func (q SCQuery) Validate() error {
	if q.Book < 1 || q.Book > 66 {
		return fmt.Errorf("%w: book must be between 1 and 66", ErrInvalidCommentaryQuery)
	}
	if q.Chapter < 1 {
		return fmt.Errorf("%w: chapter must be positive", ErrInvalidCommentaryQuery)
	}
	if q.Verse < 0 {
		return fmt.Errorf("%w: verse must be 0 (whole section) or positive", ErrInvalidCommentaryQuery)
	}
	return nil
}

// URL builds the sc.php URL for the query. The book ID is resolved to the
// FHL Engs abbreviation from AllBooks.
func (q SCQuery) URL() (*url.URL, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(scEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse FHL sc endpoint: %w", err)
	}
	return q.urlForEndpoint(endpoint), nil
}

func (q SCQuery) urlForEndpoint(endpoint *url.URL) *url.URL {
	u := *endpoint
	values := u.Query()
	values.Set("engs", AllBooks[q.Book-1].Engs)
	values.Set("chap", strconv.Itoa(q.Chapter))
	values.Set("sec", strconv.Itoa(q.Verse))
	values.Set("gb", boolParameter(q.Simplified))
	u.RawQuery = values.Encode()
	return &u
}

// ValidateSCResponse verifies the documented sc.php success contract.
func ValidateSCResponse(response SCResponse) error {
	if response.Status != "success" {
		return fmt.Errorf("%w: got %q", ErrAPIStatus, response.Status)
	}
	if response.RecordCount < 0 || response.RecordCount != len(response.Records) {
		return fmt.Errorf("%w: record_count %d does not match %d records",
			ErrInvalidSCResponse, response.RecordCount, len(response.Records))
	}
	for i, rec := range response.Records {
		if rec.Title == "" {
			return fmt.Errorf("%w: record %d: title is empty", ErrInvalidSCResponse, i)
		}
		if rec.BookName == "" {
			return fmt.Errorf("%w: record %d: book_name is empty", ErrInvalidSCResponse, i)
		}
		if rec.ComText == "" {
			return fmt.Errorf("%w: record %d: com_text is empty", ErrInvalidSCResponse, i)
		}
	}
	return nil
}
