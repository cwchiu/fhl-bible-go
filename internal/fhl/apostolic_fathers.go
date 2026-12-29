package fhl

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const (
	qafEndpoint  = "https://bible.fhl.net/json/qaf.php"
	seafEndpoint = "https://bible.fhl.net/json/seaf.php"
)

// ApostolicFathersBook identifies one of the 17 Apostolic Fathers works
// （使徒教父著作）. ID is the FHL book ID (201-217) used by seaf.php
// range_bid/range_eid; qaf.php ignores bid and locates works by full
// Chinese name instead. The seven letters of Ignatius are separate works
// (203-209); merging them shifts every later ID.
type ApostolicFathersBook struct {
	ID   int    `json:"id"`   // 201-217
	Name string `json:"name"` // full Chinese name (also the qaf.php chineses value)
	Engs string `json:"engs"` // FHL English abbreviation
}

// ApostolicFathersBooks is the ordered list of the 17 works, verified
// work by work against qaf.php responses.
var ApostolicFathersBooks = []ApostolicFathersBook{
	{201, "革利免一書", "1 Clem."},
	{202, "革利免二書", "2 Clem."},
	{203, "伊格那丟致以弗所人書", "Ign. Eph."},
	{204, "伊格那丟致馬內夏人書", "Ign. Mag."},
	{205, "伊格那丟致他拉勒人書", "Ign. Trall."},
	{206, "伊格那丟致羅馬人書", "Ign. Rom."},
	{207, "伊格那丟致非拉鐵非人書", "Ign. Phld."},
	{208, "伊格那丟致士每拿人書", "Ign. Smyrn."},
	{209, "伊格那丟致坡旅甲書", "Ign. Pol."},
	{210, "坡旅甲致腓立比人書", "Pol. Phil."},
	{211, "坡旅甲殉道記", "Mart. Pol."},
	{212, "十二使徒遺訓", "Did."},
	{213, "巴拿巴書信", "Barn."},
	{214, "黑馬牧人書", "Herm."},
	{215, "致丟格那妥書", "Diogn."},
	{216, "帕皮亞殘篇", "Frag. Papias"},
	{217, "衆長老的傳統", "Trad. Elders"},
}

// ParseApostolicFathersBook resolves a work by full Chinese name
// （革利免一書） or English abbreviation (1 Clem.).
func ParseApostolicFathersBook(name string) (ApostolicFathersBook, bool) {
	for _, book := range ApostolicFathersBooks {
		if name == book.Name || name == book.Engs {
			return book, true
		}
	}
	return ApostolicFathersBook{}, false
}

// ApostolicFathersBookByID returns the work with the given ID (201-217).
func ApostolicFathersBookByID(id int) (ApostolicFathersBook, bool) {
	for _, book := range ApostolicFathersBooks {
		if book.ID == id {
			return book, true
		}
	}
	return ApostolicFathersBook{}, false
}

// QAFQuery contains the supported qaf.php (read Apostolic Fathers)
// request parameters. The translation is fixed (afhuang), so there is no
// Version field. Unlike qsub.php, qaf.php handles gb=1 correctly: the
// Chinese book name still resolves and the output is simplified.
type QAFQuery struct {
	BookID     int    // work ID 201-217; sent as chineses, bid is ignored upstream
	Chapter    int    // chapter number
	Verse      string // "", a single verse "1", or a range "1-5"; empty = whole chapter
	Simplified bool   // false=traditional (gb=0), true=simplified (gb=1)
}

// QAFResponse is the successful response from FHL qaf.php.
type QAFResponse struct {
	Status      string                  `json:"status"`
	RecordCount int                     `json:"record_count"`
	VersionName *string                 `json:"v_name"`
	Version     string                  `json:"version"`
	Proc        int                     `json:"proc"`
	Records     []ApostolicFathersVerse `json:"record"`
}

// ApostolicFathersVerse is one verse from a qaf.php response.
type ApostolicFathersVerse struct {
	English   string `json:"engs"`
	Chinese   string `json:"chineses"`
	Chapter   int    `json:"chap"`
	Verse     int    `json:"sec"`
	BibleText string `json:"bible_text"`
}

// Validate verifies that the query can be safely sent to qaf.php.
func (q QAFQuery) Validate() error {
	if _, ok := ApostolicFathersBookByID(q.BookID); !ok {
		return fmt.Errorf("%w: book must be an apostolic-fathers book ID 201-217", ErrInvalidApostolicFathersQuery)
	}
	if q.Chapter < 1 {
		return fmt.Errorf("%w: chapter must be positive", ErrInvalidApostolicFathersQuery)
	}
	if err := validateVerseRange(q.Verse); err != nil {
		return err
	}
	return nil
}

// validateVerseRange accepts "", a single verse, or an ascending range.
func validateVerseRange(verse string) error {
	if err := validateStringLen(ErrInvalidApostolicFathersQuery, "verse", verse, MaxRefBytes); err != nil {
		return err
	}
	if verse == "" {
		return nil
	}
	parts := strings.Split(verse, "-")
	if len(parts) > 2 {
		return fmt.Errorf("%w: verse must be a single verse or range like 1-5", ErrInvalidApostolicFathersQuery)
	}
	numbers := make([]int, len(parts))
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 1 || strconv.Itoa(n) != part {
			return fmt.Errorf("%w: verse must be a positive verse number or range like 1-5", ErrInvalidApostolicFathersQuery)
		}
		numbers[i] = n
	}
	if len(numbers) == 2 && numbers[0] > numbers[1] {
		return fmt.Errorf("%w: verse range start must not exceed end", ErrInvalidApostolicFathersQuery)
	}
	return nil
}

// URL builds the qaf.php URL for the query.
func (q QAFQuery) URL() (*url.URL, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(qafEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse FHL qaf endpoint: %w", err)
	}
	return q.urlForEndpoint(endpoint), nil
}

func (q QAFQuery) urlForEndpoint(endpoint *url.URL) *url.URL {
	book, _ := ApostolicFathersBookByID(q.BookID)
	u := *endpoint
	values := u.Query()
	// qaf.php locates the work by full Chinese name and ignores bid.
	values.Set("chineses", book.Name)
	values.Set("chap", strconv.Itoa(q.Chapter))
	if q.Verse != "" {
		values.Set("sec", q.Verse)
	}
	values.Set("gb", boolParameter(q.Simplified))
	u.RawQuery = values.Encode()
	return &u
}

// ValidateQAFResponse verifies the qaf.php success contract.
func ValidateQAFResponse(response QAFResponse) error {
	if response.Status != "success" {
		return fmt.Errorf("%w: got %q", ErrAPIStatus, response.Status)
	}
	if response.RecordCount < 0 || response.RecordCount != len(response.Records) {
		return fmt.Errorf("%w: record_count %d does not match %d records",
			ErrInvalidQAFResponse, response.RecordCount, len(response.Records))
	}
	if response.Version == "" {
		return fmt.Errorf("%w: version is empty", ErrInvalidQAFResponse)
	}
	for i, rec := range response.Records {
		if rec.English == "" || rec.Chinese == "" {
			return fmt.Errorf("%w: record %d: engs/chineses is empty", ErrInvalidQAFResponse, i)
		}
		if rec.Chapter < 1 || rec.Verse < 1 {
			return fmt.Errorf("%w: record %d: invalid reference %s %d:%d",
				ErrInvalidQAFResponse, i, rec.English, rec.Chapter, rec.Verse)
		}
		if rec.BibleText == "" {
			return fmt.Errorf("%w: record %d: bible_text is empty", ErrInvalidQAFResponse, i)
		}
	}
	return nil
}

// SEAFQuery contains the supported seaf.php (search Apostolic Fathers)
// request parameters.
type SEAFQuery struct {
	Query      string           // search keyword
	RangeFrom  int              // first work ID 201-217; 0 = search all works
	RangeTo    int              // last work ID 201-217; must pair with RangeFrom
	Limit      int              // max records to return; 0 omits the limit parameter
	Offset     int              // records to skip; 0 omits the offset parameter
	CountOnly  bool             // return only record_count, no records
	IndexOnly  bool             // return references without bible_text
	Simplified bool             // false=traditional (gb=0), true=simplified (gb=1)
	Aggregate  AggregateOptions // aggregate counts instead of records; mutually exclusive with CountOnly/Limit/Offset
}

// SEAFResponse is the successful response from FHL seaf.php. Records may
// include whole-work introductions with id/chap/sec all zero. Verse text
// may contain HTML markup and a leading BOM, which the client strips.
type SEAFResponse struct {
	Status      string           `json:"status"`
	RecordCount int              `json:"record_count"`
	TotalCount  int              `json:"total_count,omitempty"`
	CountMethod string           `json:"count_method,omitempty"`
	Truncated   bool             `json:"truncated,omitempty"`
	Aggregate   *SearchAggregate `json:"aggregate,omitempty"`
	Records     []SearchRec      `json:"record,omitempty"`
}

// Validate verifies that the query can be safely sent to seaf.php.
func (q SEAFQuery) Validate() error {
	if strings.TrimSpace(q.Query) == "" || strings.TrimSpace(q.Query) != q.Query {
		return fmt.Errorf("%w: query must be non-empty and contain no surrounding whitespace", ErrInvalidApostolicFathersQuery)
	}
	if err := validateStringLen(ErrInvalidApostolicFathersQuery, "query", q.Query, MaxQueryBytes); err != nil {
		return err
	}
	if (q.RangeFrom == 0) != (q.RangeTo == 0) {
		return fmt.Errorf("%w: from-book and to-book must be used together", ErrInvalidApostolicFathersQuery)
	}
	if q.RangeFrom != 0 {
		if _, ok := ApostolicFathersBookByID(q.RangeFrom); !ok {
			return fmt.Errorf("%w: from-book must be an apostolic-fathers book ID 201-217", ErrInvalidApostolicFathersQuery)
		}
		if _, ok := ApostolicFathersBookByID(q.RangeTo); !ok {
			return fmt.Errorf("%w: to-book must be an apostolic-fathers book ID 201-217", ErrInvalidApostolicFathersQuery)
		}
		if q.RangeFrom > q.RangeTo {
			return fmt.Errorf("%w: from-book must not exceed to-book", ErrInvalidApostolicFathersQuery)
		}
	}
	if err := validateLimitOffset(ErrInvalidApostolicFathersQuery, q.Limit, q.Offset); err != nil {
		return err
	}
	if q.CountOnly && q.IndexOnly {
		return fmt.Errorf("%w: count-only and index-only are mutually exclusive", ErrInvalidApostolicFathersQuery)
	}
	if err := q.Aggregate.validate(ErrInvalidApostolicFathersQuery, q.CountOnly, q.Limit, q.Offset); err != nil {
		return err
	}
	return nil
}

// URL builds the seaf.php URL for the query.
func (q SEAFQuery) URL() (*url.URL, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(seafEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse FHL seaf endpoint: %w", err)
	}
	return q.urlForEndpoint(endpoint), nil
}

func (q SEAFQuery) urlForEndpoint(endpoint *url.URL) *url.URL {
	u := *endpoint
	values := u.Query()
	values.Set("q", q.Query)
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
	values.Set("gb", boolParameter(q.Simplified))
	u.RawQuery = values.Encode()
	return &u
}

// ValidateSEAFResponse verifies the seaf.php success contract. Whole-work
// introduction records (chap=0, sec=0) are valid; partial-zero or
// negative references are not.
func ValidateSEAFResponse(response SEAFResponse, query SEAFQuery) error {
	if response.Status != "success" {
		return fmt.Errorf("%w: got %q", ErrAPIStatus, response.Status)
	}
	if response.RecordCount < 0 {
		return fmt.Errorf("%w: record_count %d is negative", ErrInvalidSEAFResponse, response.RecordCount)
	}
	if query.CountOnly {
		if len(response.Records) != 0 {
			return fmt.Errorf("%w: count-only response contains %d records",
				ErrInvalidSEAFResponse, len(response.Records))
		}
		return nil
	}
	if response.RecordCount != len(response.Records) {
		return fmt.Errorf("%w: record_count %d does not match %d records",
			ErrInvalidSEAFResponse, response.RecordCount, len(response.Records))
	}
	for i, rec := range response.Records {
		if rec.English == "" || rec.Chinese == "" {
			return fmt.Errorf("%w: record %d: engs/chineses is empty", ErrInvalidSEAFResponse, i)
		}
		intro := rec.Chapter == 0 && rec.Verse == 0
		if !intro && (rec.Chapter < 1 || rec.Verse < 1) {
			return fmt.Errorf("%w: record %d: invalid reference %s %d:%d",
				ErrInvalidSEAFResponse, i, rec.English, rec.Chapter, rec.Verse)
		}
		if !query.IndexOnly && rec.BibleText == "" {
			return fmt.Errorf("%w: record %d: bible_text is empty", ErrInvalidSEAFResponse, i)
		}
	}
	return nil
}
