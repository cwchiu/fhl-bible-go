package fhl

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const stEndpoint = "https://bible.fhl.net/json/st.php"

// Topic book IDs (st.php N parameter).
const (
	TopicTorreyEN = 0 // Torrey's Topical Textbook (English)
	TopicNavesEN  = 1 // Nave's Topical Bible (English)
	TopicTorreyZH = 2 // Torrey 中譯
	TopicNavesZH  = 3 // Nave 中譯
	TopicAll      = 4 // all four books
)

// DefaultTopicBook is searched when the user does not pick a book:
// Torrey 中譯, the most useful default for Chinese readers.
const DefaultTopicBook = TopicTorreyZH

var topicBookNames = map[int]string{
	TopicTorreyEN: "torrey-en",
	TopicNavesEN:  "naves-en",
	TopicTorreyZH: "torrey-zh",
	TopicNavesZH:  "naves-zh",
	TopicAll:      "all",
}

// ParseTopicBook converts a CLI/MCP book name to the st.php N value.
func ParseTopicBook(name string) (int, bool) {
	for id, n := range topicBookNames {
		if n == name {
			return id, true
		}
	}
	return 0, false
}

// TopicBookName returns the CLI/MCP name for an st.php N value.
func TopicBookName(id int) string {
	if name, ok := topicBookNames[id]; ok {
		return name
	}
	return strconv.Itoa(id)
}

// STQuery contains the supported st.php request parameters. Exactly one
// mode must be selected: Keyword search, ID lookup, or List (topic index).
// The API has no limit/offset parameters; callers page client-side.
type STQuery struct {
	Book       int    // N: 0 torrey-en, 1 naves-en, 2 torrey-zh, 3 naves-zh, 4 all
	ID         int    // k: numeric topic ID (takes precedence over keyword upstream)
	Keyword    string // keyword: substring match on topic names
	List       bool   // no keyword/id: return the topic index of the book
	CountOnly  bool   // count_only=1: return only record_count
	Simplified bool   // false=traditional (gb=0), true=simplified (gb=1)
}

// STResponse is the successful response from FHL st.php. Keyword is null
// for ID and list queries. When nothing matches, record_count is 0.
type STResponse struct {
	Status      string     `json:"status"`
	Book        int        `json:"N"`
	ID          int        `json:"k"`
	Keyword     string     `json:"keyword,omitempty"`
	RecordCount int        `json:"record_count"`
	Records     []TopicRec `json:"record,omitempty"`
}

// TopicRec is one st.php topic. Text is the outline content with verse
// references embedded as "#來 11:1|", kept verbatim. In list mode the
// upstream text field carries the book number instead of content; the
// client clears it after using it to repair the malformed JSON.
type TopicRec struct {
	Book  int    `json:"book"` // 0 torrey-en, 1 naves-en, 2 torrey-zh, 3 naves-zh
	ID    string `json:"id"`   // e.g. "T0000191"
	Topic string `json:"topic"`
	Text  string `json:"text"`
}

// Validate verifies that the query can be safely sent to st.php.
func (q STQuery) Validate() error {
	if q.Book < TopicTorreyEN || q.Book > TopicAll {
		return fmt.Errorf("%w: book must be 0-4", ErrInvalidTopicQuery)
	}
	if q.ID < 0 {
		return fmt.Errorf("%w: id must not be negative", ErrInvalidTopicQuery)
	}
	modes := 0
	if q.Keyword != "" {
		modes++
		if strings.TrimSpace(q.Keyword) != q.Keyword {
			return fmt.Errorf("%w: keyword must contain no surrounding whitespace", ErrInvalidTopicQuery)
		}
		if err := validateStringLen(ErrInvalidTopicQuery, "keyword", q.Keyword, MaxQueryBytes); err != nil {
			return err
		}
	}
	if q.ID > 0 {
		modes++
	}
	if q.List {
		modes++
	}
	if modes != 1 {
		return fmt.Errorf("%w: exactly one of keyword, id, or list is required", ErrInvalidTopicQuery)
	}
	return nil
}

// URL builds the st.php URL for the query.
func (q STQuery) URL() (*url.URL, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(stEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse FHL st endpoint: %w", err)
	}
	return q.urlForEndpoint(endpoint), nil
}

func (q STQuery) urlForEndpoint(endpoint *url.URL) *url.URL {
	u := *endpoint
	values := u.Query()
	values.Set("N", strconv.Itoa(q.Book))
	if q.ID > 0 {
		values.Set("k", strconv.Itoa(q.ID))
	}
	if q.Keyword != "" {
		values.Set("keyword", q.Keyword)
	}
	if q.CountOnly {
		values.Set("count_only", "1")
	}
	values.Set("gb", boolParameter(q.Simplified))
	u.RawQuery = values.Encode()
	return &u
}

// ValidateSTResponse verifies the st.php success contract. With
// count_only the record field is absent and only the count is checked.
func ValidateSTResponse(response STResponse, countOnly bool) error {
	if response.Status != "success" {
		return fmt.Errorf("%w: got %q", ErrAPIStatus, response.Status)
	}
	if response.RecordCount < 0 {
		return fmt.Errorf("%w: negative record_count %d", ErrInvalidSTResponse, response.RecordCount)
	}
	if countOnly {
		return nil
	}
	if response.RecordCount != len(response.Records) {
		return fmt.Errorf("%w: record_count %d does not match %d records",
			ErrInvalidSTResponse, response.RecordCount, len(response.Records))
	}
	for i, rec := range response.Records {
		if rec.ID == "" || rec.Topic == "" {
			return fmt.Errorf("%w: record %d: id/topic is empty", ErrInvalidSTResponse, i)
		}
		if rec.Book < TopicTorreyEN || rec.Book > TopicNavesZH {
			return fmt.Errorf("%w: record %d: invalid book %d", ErrInvalidSTResponse, i, rec.Book)
		}
	}
	return nil
}
