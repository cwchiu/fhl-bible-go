package fhl

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const (
	qsubEndpoint  = "https://bible.fhl.net/json/qsub.php"
	sesubEndpoint = "https://bible.fhl.net/json/sesub.php"
)

// Apocrypha translation codes accepted by qsub.php/sesub.php. c1933 is the
// API default; chdc verse text contains HTML markup, which the client
// strips before returning (see ApocryphaClient).
const (
	ApocryphaVersionDefault = "c1933"
	ApocryphaVersionCHDC    = "chdc"
)

// ApocryphaBook identifies one of the 15 deuterocanonical (次經) books.
// ID is the FHL book ID (101-115) used by sesub.php range_bid/range_eid;
// qsub.php ignores bid and locates books by Chinese abbreviation instead.
type ApocryphaBook struct {
	ID      int    `json:"id"`       // 101-115
	Chinese string `json:"chineses"` // FHL Chinese abbreviation (chineses)
	Name    string `json:"name"`     // full Chinese name
	Engs    string `json:"engs"`     // FHL short English abbreviation
}

// ApocryphaBooks is the ordered list of the 15 apocrypha books. Note that
// 以斯帖補編 uses engs "Re", which would collide with Revelation outside
// this table; it is only meaningful within the apocrypha endpoints.
var ApocryphaBooks = []ApocryphaBook{
	{101, "馬一", "瑪喀比傳上卷", "1Mc"},
	{102, "馬二", "瑪喀比傳下卷", "2Mc"},
	{103, "比", "多比傳", "Tb"},
	{104, "滴", "猶滴傳", "Jth"},
	{105, "便", "便西拉智訓", "Sir"},
	{106, "所", "所羅門智訓", "Ws"},
	{107, "拉上", "以斯拉續編上卷", "1Es"},
	{108, "拉下", "以斯拉續編下卷", "2Es"},
	{109, "巴", "巴錄書", "Bar"},
	{110, "耶信", "耶利米書信", "EpJer"},
	{111, "禱", "瑪拿西禱言", "PrM"},
	{112, "童", "三童歌", "STHC"},
	{113, "蘇", "蘇撒拿傳", "Sus"},
	{114, "勒", "比勒與大龍", "Bel"},
	{115, "斯補", "以斯帖補編", "Re"},
}

// ParseApocryphaBook resolves a book by any of its three names: Chinese
// abbreviation (馬一), full Chinese name (瑪喀比傳上卷), or English
// abbreviation (1Mc).
func ParseApocryphaBook(name string) (ApocryphaBook, bool) {
	for _, book := range ApocryphaBooks {
		if name == book.Chinese || name == book.Name || name == book.Engs {
			return book, true
		}
	}
	return ApocryphaBook{}, false
}

// ApocryphaBookByID returns the apocrypha book with the given ID (101-115).
func ApocryphaBookByID(id int) (ApocryphaBook, bool) {
	for _, book := range ApocryphaBooks {
		if book.ID == id {
			return book, true
		}
	}
	return ApocryphaBook{}, false
}

func validateApocryphaVersion(version string) error {
	switch version {
	case "", ApocryphaVersionDefault, ApocryphaVersionCHDC:
		return nil
	default:
		return fmt.Errorf("version must be %s or %s", ApocryphaVersionDefault, ApocryphaVersionCHDC)
	}
}

// QSubQuery contains the supported qsub.php (read apocrypha verses)
// request parameters. There is deliberately no Simplified field: qsub.php
// misparses the chineses parameter when gb=1 (it falls back to 拉上), so
// simplified output is only available in search mode (sesub.php).
type QSubQuery struct {
	BookID  int    // apocrypha book ID 101-115; sent as chineses, bid is ignored upstream
	Chapter int    // chapter number
	Verse   string // "", a single verse "1", or a range "1-5"; empty = whole chapter
	Version string // c1933 (default) or chdc; empty omits the parameter
}

// QSubResponse is the successful response from FHL qsub.php.
type QSubResponse struct {
	Status      string           `json:"status"`
	RecordCount int              `json:"record_count"`
	VersionName *string          `json:"v_name"`
	Version     string           `json:"version"`
	Proc        int              `json:"proc"`
	Records     []ApocryphaVerse `json:"record"`
}

// ApocryphaVerse is one verse from a qsub.php response. There is no bid
// field; identify the book by English/Chinese abbreviation.
type ApocryphaVerse struct {
	English   string `json:"engs"`
	Chinese   string `json:"chineses"`
	Chapter   int    `json:"chap"`
	Verse     int    `json:"sec"`
	BibleText string `json:"bible_text"`
}

// Validate verifies that the query can be safely sent to qsub.php.
func (q QSubQuery) Validate() error {
	if _, ok := ApocryphaBookByID(q.BookID); !ok {
		return fmt.Errorf("%w: book must be an apocrypha book ID 101-115", ErrInvalidApocryphaQuery)
	}
	if q.Chapter < 1 {
		return fmt.Errorf("%w: chapter must be positive", ErrInvalidApocryphaQuery)
	}
	if err := validateApocryphaVerse(q.Verse); err != nil {
		return err
	}
	if err := validateApocryphaVersion(q.Version); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidApocryphaQuery, err)
	}
	return nil
}

// validateApocryphaVerse accepts "", a single verse, or an ascending range.
func validateApocryphaVerse(verse string) error {
	if err := validateStringLen(ErrInvalidApocryphaQuery, "verse", verse, MaxRefBytes); err != nil {
		return err
	}
	if verse == "" {
		return nil
	}
	parts := strings.Split(verse, "-")
	if len(parts) > 2 {
		return fmt.Errorf("%w: verse must be a single verse or range like 1-5", ErrInvalidApocryphaQuery)
	}
	numbers := make([]int, len(parts))
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 1 || strconv.Itoa(n) != part {
			return fmt.Errorf("%w: verse must be a positive verse number or range like 1-5", ErrInvalidApocryphaQuery)
		}
		numbers[i] = n
	}
	if len(numbers) == 2 && numbers[0] > numbers[1] {
		return fmt.Errorf("%w: verse range start must not exceed end", ErrInvalidApocryphaQuery)
	}
	return nil
}

// URL builds the qsub.php URL for the query.
func (q QSubQuery) URL() (*url.URL, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(qsubEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse FHL qsub endpoint: %w", err)
	}
	return q.urlForEndpoint(endpoint), nil
}

func (q QSubQuery) urlForEndpoint(endpoint *url.URL) *url.URL {
	book, _ := ApocryphaBookByID(q.BookID)
	u := *endpoint
	values := u.Query()
	// qsub.php locates the book by chineses and ignores bid; gb is never
	// sent because gb=1 breaks chineses parsing upstream.
	values.Set("chineses", book.Chinese)
	values.Set("chap", strconv.Itoa(q.Chapter))
	if q.Verse != "" {
		values.Set("sec", q.Verse)
	}
	if q.Version != "" {
		values.Set("version", q.Version)
	}
	u.RawQuery = values.Encode()
	return &u
}

// ValidateQSubResponse verifies the qsub.php success contract.
func ValidateQSubResponse(response QSubResponse) error {
	if response.Status != "success" {
		return fmt.Errorf("%w: got %q", ErrAPIStatus, response.Status)
	}
	if response.RecordCount < 0 || response.RecordCount != len(response.Records) {
		return fmt.Errorf("%w: record_count %d does not match %d records",
			ErrInvalidQSubResponse, response.RecordCount, len(response.Records))
	}
	if response.Version == "" {
		return fmt.Errorf("%w: version is empty", ErrInvalidQSubResponse)
	}
	for i, rec := range response.Records {
		if rec.English == "" || rec.Chinese == "" {
			return fmt.Errorf("%w: record %d: engs/chineses is empty", ErrInvalidQSubResponse, i)
		}
		if rec.Chapter < 1 || rec.Verse < 1 {
			return fmt.Errorf("%w: record %d: invalid reference %s %d:%d",
				ErrInvalidQSubResponse, i, rec.English, rec.Chapter, rec.Verse)
		}
		if rec.BibleText == "" {
			return fmt.Errorf("%w: record %d: bible_text is empty", ErrInvalidQSubResponse, i)
		}
	}
	return nil
}

// SESubQuery contains the supported sesub.php (search apocrypha verses)
// request parameters.
type SESubQuery struct {
	Version    string           // c1933 (default) or chdc; empty omits the parameter
	Query      string           // search keyword
	RangeFrom  int              // first apocrypha book ID 101-115; 0 = search all books
	RangeTo    int              // last apocrypha book ID 101-115; must pair with RangeFrom
	Limit      int              // max records to return; 0 omits the limit parameter
	Offset     int              // records to skip; 0 omits the offset parameter
	CountOnly  bool             // return only record_count, no records
	IndexOnly  bool             // return references without bible_text
	Simplified bool             // false=traditional (gb=0), true=simplified (gb=1)
	Aggregate  AggregateOptions // aggregate counts instead of records; mutually exclusive with CountOnly/Limit/Offset
}

// SESubResponse is the successful response from FHL sesub.php. When
// count_only=1 the record field is absent; when index_only=1 records
// carry no bible_text. As with se.php, limit affects record_count: it is
// the number of records returned, not the total matches.
type SESubResponse struct {
	Status      string           `json:"status"`
	RecordCount int              `json:"record_count"`
	TotalCount  int              `json:"total_count,omitempty"`
	CountMethod string           `json:"count_method,omitempty"`
	Truncated   bool             `json:"truncated,omitempty"`
	Aggregate   *SearchAggregate `json:"aggregate,omitempty"`
	Records     []SearchRec      `json:"record,omitempty"`
}

// Validate verifies that the query can be safely sent to sesub.php.
func (q SESubQuery) Validate() error {
	if strings.TrimSpace(q.Query) == "" || strings.TrimSpace(q.Query) != q.Query {
		return fmt.Errorf("%w: query must be non-empty and contain no surrounding whitespace", ErrInvalidApocryphaQuery)
	}
	if err := validateStringLen(ErrInvalidApocryphaQuery, "query", q.Query, MaxQueryBytes); err != nil {
		return err
	}
	if err := validateApocryphaVersion(q.Version); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidApocryphaQuery, err)
	}
	if (q.RangeFrom == 0) != (q.RangeTo == 0) {
		return fmt.Errorf("%w: from-book and to-book must be used together", ErrInvalidApocryphaQuery)
	}
	if q.RangeFrom != 0 {
		if _, ok := ApocryphaBookByID(q.RangeFrom); !ok {
			return fmt.Errorf("%w: from-book must be an apocrypha book ID 101-115", ErrInvalidApocryphaQuery)
		}
		if _, ok := ApocryphaBookByID(q.RangeTo); !ok {
			return fmt.Errorf("%w: to-book must be an apocrypha book ID 101-115", ErrInvalidApocryphaQuery)
		}
		if q.RangeFrom > q.RangeTo {
			return fmt.Errorf("%w: from-book must not exceed to-book", ErrInvalidApocryphaQuery)
		}
	}
	if err := validateLimitOffset(ErrInvalidApocryphaQuery, q.Limit, q.Offset); err != nil {
		return err
	}
	if q.CountOnly && q.IndexOnly {
		return fmt.Errorf("%w: count-only and index-only are mutually exclusive", ErrInvalidApocryphaQuery)
	}
	if err := q.Aggregate.validate(ErrInvalidApocryphaQuery, q.CountOnly, q.Limit, q.Offset); err != nil {
		return err
	}
	return nil
}

// URL builds the sesub.php URL for the query.
func (q SESubQuery) URL() (*url.URL, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(sesubEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse FHL sesub endpoint: %w", err)
	}
	return q.urlForEndpoint(endpoint), nil
}

func (q SESubQuery) urlForEndpoint(endpoint *url.URL) *url.URL {
	u := *endpoint
	values := u.Query()
	values.Set("q", q.Query)
	if q.Version != "" {
		values.Set("VERSION", q.Version)
	}
	if q.RangeFrom != 0 {
		values.Set("RANGE", strconv.Itoa(SearchRangeBooks))
		values.Set("range_bid", strconv.Itoa(q.RangeFrom))
		values.Set("range_eid", strconv.Itoa(q.RangeTo))
	} else {
		values.Set("RANGE", strconv.Itoa(SearchRangeAll))
	}
	if q.Limit > 0 {
		values.Set("limit", strconv.Itoa(q.Limit))
	}
	if q.Offset > 0 {
		values.Set("offset", strconv.Itoa(q.Offset))
	}
	if q.CountOnly {
		values.Set("count_only", "1")
	}
	if q.IndexOnly {
		values.Set("index_only", "1")
	}
	// Unlike qsub.php, sesub.php handles gb=1 correctly: a traditional
	// keyword still matches and the output is converted to simplified.
	values.Set("gb", boolParameter(q.Simplified))
	u.RawQuery = values.Encode()
	return &u
}

// ValidateSESubResponse verifies the sesub.php success contract for the
// given query mode.
func ValidateSESubResponse(response SESubResponse, query SESubQuery) error {
	if response.Status != "success" {
		return fmt.Errorf("%w: got %q", ErrAPIStatus, response.Status)
	}
	if response.RecordCount < 0 {
		return fmt.Errorf("%w: record_count %d is negative", ErrInvalidSESubResponse, response.RecordCount)
	}
	if query.CountOnly {
		if len(response.Records) != 0 {
			return fmt.Errorf("%w: count-only response contains %d records",
				ErrInvalidSESubResponse, len(response.Records))
		}
		return nil
	}
	if response.RecordCount != len(response.Records) {
		return fmt.Errorf("%w: record_count %d does not match %d records",
			ErrInvalidSESubResponse, response.RecordCount, len(response.Records))
	}
	for i, rec := range response.Records {
		if rec.English == "" || rec.Chinese == "" {
			return fmt.Errorf("%w: record %d: engs/chineses is empty", ErrInvalidSESubResponse, i)
		}
		if rec.Chapter < 1 || rec.Verse < 1 {
			return fmt.Errorf("%w: record %d: invalid reference %s %d:%d",
				ErrInvalidSESubResponse, i, rec.English, rec.Chapter, rec.Verse)
		}
		if !query.IndexOnly && rec.BibleText == "" {
			return fmt.Errorf("%w: record %d: bible_text is empty", ErrInvalidSESubResponse, i)
		}
	}
	return nil
}

var htmlTagPattern = regexp.MustCompile(`<[^>]*>`)

// stripHTMLTags removes HTML markup (the chdc translation wraps verse text
// in tags such as <p> and <u>) and unescapes HTML entities.
func stripHTMLTags(text string) string {
	stripped := html.UnescapeString(htmlTagPattern.ReplaceAllString(text, ""))
	return strings.TrimSpace(strings.ReplaceAll(stripped, "\u00a0", " "))
}
