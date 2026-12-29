package fhl

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const seEndpoint = "https://bible.fhl.net/json/se.php"

// Search modes for the se.php orig parameter.
const (
	SearchKeyword = 0 // 經文關鍵字
	SearchGreek   = 1 // 希臘文 Strong's number
	SearchHebrew  = 2 // 希伯來文 Strong's number
)

// Search ranges for the se.php RANGE parameter.
const (
	SearchRangeAll   = 0
	SearchRangeNT    = 1
	SearchRangeOT    = 2
	SearchRangeBooks = 3 // custom book range via RangeFrom/RangeTo
)

// SEQuery contains the supported se.php request parameters.
type SEQuery struct {
	Version    string           // translation code; empty uses the API default (unv)
	Orig       int              // SearchKeyword, SearchGreek, or SearchHebrew
	Query      string           // keyword, or a positive Strong's number when Orig != 0
	Range      int              // SearchRangeAll, NT, OT, or Books
	RangeFrom  int              // first book ID 1-66; only for SearchRangeBooks
	RangeTo    int              // last book ID 1-66; only for SearchRangeBooks
	Limit      int              // max records to return; 0 returns all matches (client paginates)
	Offset     int              // records to skip; 0 omits the offset parameter
	Simplified bool             // false=traditional (gb=0), true=simplified (gb=1)
	CountOnly  bool             // return only record_count, no records
	IndexOnly  bool             // return references without bible_text
	Aggregate  AggregateOptions // aggregate counts instead of records; mutually exclusive with CountOnly/Limit/Offset
}

// SEResponse is the documented successful response from FHL se.php, plus
// pagination metadata filled in by SearchClient (upstream does not send
// those fields). Orig is echoed as a string. When count_only=1 the record
// field is absent; when index_only=1 records carry no bible_text. Note
// that limit affects record_count: it is the number of records returned
// in this page, while total_count is the exact number of matching verses
// (one record per distinct verse, in canonical order).
type SEResponse struct {
	Status      string           `json:"status"`
	Orig        string           `json:"orig"`
	Key         string           `json:"key"`
	RecordCount int              `json:"record_count"`
	TotalCount  int              `json:"total_count"`
	Offset      int              `json:"offset"`
	Limit       int              `json:"limit"`
	HasMore     bool             `json:"has_more"`
	Truncated   bool             `json:"truncated"`
	CountMethod string           `json:"count_method,omitempty"`
	Aggregate   *SearchAggregate `json:"aggregate,omitempty"`
	Records     []SearchRec      `json:"record,omitempty"`
}

// SearchRec is one search result from an se.php response. There is no bid
// field; identify the book by English/Chinese abbreviation.
type SearchRec struct {
	ID        int    `json:"id"` // absolute verse ID
	Chinese   string `json:"chineses"`
	English   string `json:"engs"`
	Chapter   int    `json:"chap"`
	Verse     int    `json:"sec"`
	BibleText string `json:"bible_text,omitempty"`
}

// Validate verifies that the query can be safely sent to se.php.
func (q SEQuery) Validate() error {
	if strings.TrimSpace(q.Query) == "" || strings.TrimSpace(q.Query) != q.Query {
		return fmt.Errorf("%w: query must be non-empty and contain no surrounding whitespace", ErrInvalidSearchQuery)
	}
	if err := validateStringLen(ErrInvalidSearchQuery, "query", q.Query, MaxQueryBytes); err != nil {
		return err
	}
	if err := validateStringLen(ErrInvalidSearchQuery, "version", q.Version, MaxRefBytes); err != nil {
		return err
	}
	if q.Orig < SearchKeyword || q.Orig > SearchHebrew {
		return fmt.Errorf("%w: orig must be 0 (keyword), 1 (greek), or 2 (hebrew)", ErrInvalidSearchQuery)
	}
	if q.Orig != SearchKeyword {
		n, err := strconv.Atoi(q.Query)
		if err != nil || n < 1 || strconv.Itoa(n) != q.Query {
			return fmt.Errorf("%w: query must be a positive Strong's number for greek/hebrew search", ErrInvalidSearchQuery)
		}
	}
	if q.Version != "" && strings.TrimSpace(q.Version) != q.Version {
		return fmt.Errorf("%w: version must contain no surrounding whitespace", ErrInvalidSearchQuery)
	}
	switch q.Range {
	case SearchRangeAll, SearchRangeNT, SearchRangeOT:
		if q.RangeFrom != 0 || q.RangeTo != 0 {
			return fmt.Errorf("%w: book range is only valid with RANGE=3", ErrInvalidSearchQuery)
		}
	case SearchRangeBooks:
		if q.RangeFrom < 1 || q.RangeFrom > 66 || q.RangeTo < 1 || q.RangeTo > 66 {
			return fmt.Errorf("%w: range books must be between 1 and 66", ErrInvalidSearchQuery)
		}
		if q.RangeFrom > q.RangeTo {
			return fmt.Errorf("%w: range from-book must not exceed to-book", ErrInvalidSearchQuery)
		}
	default:
		return fmt.Errorf("%w: range must be 0 (all), 1 (nt), 2 (ot), or 3 (books)", ErrInvalidSearchQuery)
	}
	if err := validateLimitOffset(ErrInvalidSearchQuery, q.Limit, q.Offset); err != nil {
		return err
	}
	if q.CountOnly && q.IndexOnly {
		return fmt.Errorf("%w: count-only and index-only are mutually exclusive", ErrInvalidSearchQuery)
	}
	if err := q.Aggregate.validate(ErrInvalidSearchQuery, q.CountOnly, q.Limit, q.Offset); err != nil {
		return err
	}
	return nil
}

// URL builds the se.php URL for the query.
func (q SEQuery) URL() (*url.URL, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(seEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse FHL se endpoint: %w", err)
	}
	return q.urlForEndpoint(endpoint), nil
}

func (q SEQuery) urlForEndpoint(endpoint *url.URL) *url.URL {
	u := *endpoint
	values := u.Query()
	if q.Version != "" {
		values.Set("VERSION", q.Version)
	}
	values.Set("orig", strconv.Itoa(q.Orig))
	values.Set("q", q.Query)
	values.Set("RANGE", strconv.Itoa(q.Range))
	if q.Range == SearchRangeBooks {
		values.Set("range_bid", strconv.Itoa(q.RangeFrom))
		values.Set("range_eid", strconv.Itoa(q.RangeTo))
	}
	if q.Limit > 0 {
		values.Set("limit", strconv.Itoa(q.Limit))
	}
	if q.Offset > 0 {
		values.Set("offset", strconv.Itoa(q.Offset))
	}
	values.Set("gb", boolParameter(q.Simplified))
	if q.CountOnly {
		values.Set("count_only", "1")
	}
	if q.IndexOnly {
		values.Set("index_only", "1")
	}
	u.RawQuery = values.Encode()
	return &u
}

// ValidateSEResponse verifies the documented se.php success contract for the
// given query mode. In count-only mode record_count is the total number of
// matches and no records are returned; otherwise record_count must equal the
// number of records returned.
func ValidateSEResponse(response SEResponse, query SEQuery) error {
	// se.php count-only queries matching more than 500 verses return
	// status "Fail: record count > 500" but still carry the exact total in
	// record_count; that is a usable count, not an error.
	countOverflow := query.CountOnly && len(response.Records) == 0 &&
		response.RecordCount > 500 &&
		strings.Contains(response.Status, "record count > 500")
	if response.Status != "success" && !countOverflow {
		return fmt.Errorf("%w: got %q", ErrAPIStatus, response.Status)
	}
	if response.RecordCount < 0 {
		return fmt.Errorf("%w: record_count %d is negative", ErrInvalidSEResponse, response.RecordCount)
	}
	if response.Orig != "" && response.Orig != strconv.Itoa(query.Orig) {
		return fmt.Errorf("%w: orig %q does not match query orig %d",
			ErrInvalidSEResponse, response.Orig, query.Orig)
	}
	if query.CountOnly {
		if len(response.Records) != 0 {
			return fmt.Errorf("%w: count-only response contains %d records",
				ErrInvalidSEResponse, len(response.Records))
		}
		return nil
	}
	if response.RecordCount != len(response.Records) {
		return fmt.Errorf("%w: record_count %d does not match %d records",
			ErrInvalidSEResponse, response.RecordCount, len(response.Records))
	}
	for i, rec := range response.Records {
		if rec.English == "" || rec.Chinese == "" {
			return fmt.Errorf("%w: record %d: engs/chineses is empty", ErrInvalidSEResponse, i)
		}
		if rec.Chapter < 1 || rec.Verse < 1 {
			return fmt.Errorf("%w: record %d: invalid reference %s %d:%d",
				ErrInvalidSEResponse, i, rec.English, rec.Chapter, rec.Verse)
		}
		if !query.IndexOnly && rec.BibleText == "" {
			return fmt.Errorf("%w: record %d: bible_text is empty", ErrInvalidSEResponse, i)
		}
	}
	return nil
}
