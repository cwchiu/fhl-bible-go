package fhl

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const qbEndpoint = "https://bible.fhl.net/api/qb.php"

// QBQuery contains the supported qb.php request parameters.
type QBQuery struct {
	Book       int
	Chapter    int
	Verse      string
	Version    string
	Strong     bool
	Simplified bool
}

// QBResponse is the documented successful response from FHL qb.php.
type QBResponse struct {
	Status      string     `json:"status"`
	RecordCount int        `json:"record_count"`
	VersionName *string    `json:"v_name"`
	Version     string     `json:"version"`
	Proc        int        `json:"proc"`
	Records     []Verse    `json:"record"`
	Previous    *Reference `json:"prev"`
	Next        *Reference `json:"next"`
}

// Verse is one Bible verse from a qb.php response.
type Verse struct {
	Book      int    `json:"bid"`
	English   string `json:"engs"`
	Chinese   string `json:"chineses"`
	Chapter   int    `json:"chap"`
	Verse     int    `json:"sec"`
	BibleText string `json:"bible_text"`
}

// Reference identifies an adjacent verse from a qb.php response.
type Reference struct {
	Book    int    `json:"bid"`
	Chinese string `json:"chineses"`
	English string `json:"engs"`
	Chapter int    `json:"chap"`
	Verse   int    `json:"sec"`
}

// Validate verifies that a query can be safely sent to qb.php.
func (q QBQuery) Validate() error {
	if q.Book < 1 || q.Book > 66 {
		return fmt.Errorf("%w: book must be between 1 and 66", ErrInvalidQuery)
	}
	if q.Chapter < 1 {
		return fmt.Errorf("%w: chapter must be positive", ErrInvalidQuery)
	}
	if strings.TrimSpace(q.Version) == "" || strings.TrimSpace(q.Version) != q.Version {
		return fmt.Errorf("%w: version must be non-empty and contain no surrounding whitespace", ErrInvalidQuery)
	}
	if err := validateStringLen(ErrInvalidQuery, "version", q.Version, MaxRefBytes); err != nil {
		return err
	}
	return ValidateVerseExpression(q.Verse)
}

// URL builds the fixed FHL qb.php URL for the query.
func (q QBQuery) URL() (*url.URL, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(qbEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse FHL qb endpoint: %w", err)
	}
	return q.urlForEndpoint(endpoint), nil
}

func (q QBQuery) urlForEndpoint(endpoint *url.URL) *url.URL {
	u := *endpoint
	values := u.Query()
	values.Set("bid", strconv.Itoa(q.Book))
	values.Set("chap", strconv.Itoa(q.Chapter))
	values.Set("version", resolveAPIVersion(q.Version, q.Book))
	values.Set("strong", boolParameter(q.Strong))
	values.Set("gb", boolParameter(q.Simplified))
	if q.Verse != "" {
		values.Set("sec", q.Verse)
	}
	u.RawQuery = values.Encode()
	return &u
}

// resolveAPIVersion translates virtual version aliases to the actual FHL API
// version codes. The "org" alias selects the original-language text for the
// given book: BHS Hebrew for the Old Testament (books 1–39) and UBS6 Greek
// for the New Testament (books 40–66).
func resolveAPIVersion(version string, book int) string {
	if version == "org" {
		if book <= 39 {
			return "bhs"
		}
		return "gnt6"
	}
	return version
}

func boolParameter(value bool) string {
	if value {
		return "1"
	}
	return "0"
}

// ValidateVerseExpression validates qb.php's documented sec expression grammar.
// Accepts: single verse (1), range (1-5), list (1,5,6), combined (1-2,5,8-3).
// Does not reorder or evaluate range direction; the API explicitly supports "8-3".
func ValidateVerseExpression(expression string) error {
	if err := validateStringLen(ErrInvalidQuery, "verse", expression, MaxRefBytes); err != nil {
		return err
	}
	if expression == "" {
		return nil
	}
	if strings.TrimSpace(expression) != expression {
		return fmt.Errorf("%w: verse expression must not contain surrounding whitespace", ErrInvalidQuery)
	}
	for _, term := range strings.Split(expression, ",") {
		if term == "" {
			return fmt.Errorf("%w: verse expression contains an empty term", ErrInvalidQuery)
		}
		parts := strings.Split(term, "-")
		if len(parts) > 2 {
			return fmt.Errorf("%w: verse range %q has too many hyphens", ErrInvalidQuery, term)
		}
		for _, part := range parts {
			if err := validatePositiveNumber(part); err != nil {
				return fmt.Errorf("%w: verse term %q: %w", ErrInvalidQuery, term, err)
			}
		}
	}
	return nil
}

func validatePositiveNumber(value string) error {
	if value == "" {
		return errors.New("must not be empty")
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return errors.New("must contain only decimal digits")
		}
	}
	n, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return errors.New("is out of range")
	}
	if n == 0 {
		return errors.New("must be positive")
	}
	return nil
}

// ValidateQBResponse verifies the documented qb.php success contract.
func ValidateQBResponse(response QBResponse, query QBQuery) error {
	if response.Status != "success" {
		return fmt.Errorf("%w: got %q", ErrAPIStatus, response.Status)
	}
	if response.RecordCount < 0 || response.RecordCount != len(response.Records) {
		return fmt.Errorf("%w: record_count %d does not match %d records", ErrInvalidResponse, response.RecordCount, len(response.Records))
	}
	if response.Version == "" {
		return fmt.Errorf("%w: version is empty", ErrInvalidResponse)
	}
	for i, verse := range response.Records {
		if err := validateVerse(verse); err != nil {
			return fmt.Errorf("%w: record %d: %w", ErrInvalidResponse, i, err)
		}
		if verse.Book != query.Book || verse.Chapter != query.Chapter {
			return fmt.Errorf("%w: record %d does not match requested book and chapter", ErrInvalidResponse, i)
		}
	}
	if response.Previous != nil {
		if err := validateReference(*response.Previous); err != nil {
			return fmt.Errorf("%w: previous reference: %w", ErrInvalidResponse, err)
		}
	}
	if response.Next != nil {
		if err := validateReference(*response.Next); err != nil {
			return fmt.Errorf("%w: next reference: %w", ErrInvalidResponse, err)
		}
	}
	return nil
}

func validateVerse(v Verse) error {
	if err := validateReference(Reference{
		Book: v.Book, Chinese: v.Chinese, English: v.English, Chapter: v.Chapter, Verse: v.Verse,
	}); err != nil {
		return err
	}
	if v.BibleText == "" {
		return errors.New("bible_text is empty")
	}
	return nil
}

func validateReference(r Reference) error {
	if r.Book < 1 || r.Book > 66 {
		return errors.New("book is outside 1 through 66")
	}
	if r.Chinese == "" || r.English == "" {
		return errors.New("book abbreviation is empty")
	}
	if r.Chapter < 1 || r.Verse < 1 {
		return errors.New("chapter and verse must be positive")
	}
	return nil
}
