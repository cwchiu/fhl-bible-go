package fhl

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const scEndpoint = "https://bible.fhl.net/json/sc.php"

// SCQuery contains the supported sc.php request parameters.
type SCQuery struct {
	Book    int   // 1-66; resolved to Engs internally
	Chapter int   // positive
	Verse   int   // 0 = whole chapter section; positive = specific verse
	Sources []int // commentary source IDs (sc.php book param, e.g. 4=串珠);
	// empty omits the book parameter and keeps the API default set
	Simplified bool // false=traditional (gb=0), true=simplified (gb=1)
}

// CommentarySource is one valid commentary source from sc.php?validbook=1.
type CommentarySource struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// SCValidBookResponse is the sc.php?validbook=1 response listing the valid
// commentary sources. It cannot be combined with other parameters.
type SCValidBookResponse struct {
	Status      string             `json:"status,omitempty"`
	RecordCount int                `json:"record_count"`
	Records     []CommentarySource `json:"record"`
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
// The "book" field is empty for the default source set and carries the
// source ID (e.g. "4" for 串珠) when a single source is selected.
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
	seen := make(map[int]bool, len(q.Sources))
	for _, source := range q.Sources {
		if source < 1 {
			return fmt.Errorf("%w: source IDs must be positive", ErrInvalidCommentaryQuery)
		}
		if seen[source] {
			return fmt.Errorf("%w: duplicate source ID %d", ErrInvalidCommentaryQuery, source)
		}
		seen[source] = true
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
	if len(q.Sources) > 0 {
		ids := make([]string, len(q.Sources))
		for i, source := range q.Sources {
			ids[i] = strconv.Itoa(source)
		}
		values.Set("book", strings.Join(ids, ","))
	}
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

// ValidBookURL builds the sc.php?validbook=1 URL listing valid commentary
// sources. Per the API documentation it cannot be combined with other
// parameters except gb.
func ValidBookURL(simplified bool) (*url.URL, error) {
	endpoint, err := url.Parse(scEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse FHL sc endpoint: %w", err)
	}
	return validBookURLForEndpoint(endpoint, simplified), nil
}

func validBookURLForEndpoint(endpoint *url.URL, simplified bool) *url.URL {
	u := *endpoint
	values := u.Query()
	values.Set("validbook", "1")
	values.Set("gb", boolParameter(simplified))
	u.RawQuery = values.Encode()
	return &u
}

// ValidateSCValidBookResponse verifies the sc.php?validbook=1 contract.
// The status field is tolerated when absent but must be "success" if present.
func ValidateSCValidBookResponse(response SCValidBookResponse) error {
	if response.Status != "" && response.Status != "success" {
		return fmt.Errorf("%w: got %q", ErrAPIStatus, response.Status)
	}
	if response.RecordCount < 0 || response.RecordCount != len(response.Records) {
		return fmt.Errorf("%w: record_count %d does not match %d records",
			ErrInvalidSCResponse, response.RecordCount, len(response.Records))
	}
	for i, rec := range response.Records {
		if rec.ID < 1 {
			return fmt.Errorf("%w: record %d: id must be positive", ErrInvalidSCResponse, i)
		}
		if rec.Name == "" {
			return fmt.Errorf("%w: record %d: name is empty", ErrInvalidSCResponse, i)
		}
	}
	return nil
}
