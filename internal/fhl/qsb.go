package fhl

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

const qsbEndpoint = "https://bible.fhl.net/json/qsb.php"

// QSBQuery contains the supported qsb.php request parameters.
// Ref is a reference string such as "約 3:16" or "John 3:16-18".
// qsb.php does not support simplified Chinese (gb=1 breaks Chinese
// abbreviation parsing) or Strong's numbers, so neither is offered.
type QSBQuery struct {
	Ref     string
	Version string
}

// QSBResponse is the qsb.php response. Records reuse Verse; qsb.php does
// not return bid, so Verse.Book is always zero.
type QSBResponse struct {
	Status      string  `json:"status"`
	RecordCount int     `json:"record_count"`
	Proc        int     `json:"proc"`
	Records     []Verse `json:"record"`
}

// Validate verifies that a query can be safely sent to qsb.php.
func (q QSBQuery) Validate() error {
	if strings.TrimSpace(q.Ref) == "" {
		return fmt.Errorf("%w: ref must be non-empty", ErrInvalidQSBQuery)
	}
	if err := validateStringLen(ErrInvalidQSBQuery, "ref", q.Ref, MaxRefBytes); err != nil {
		return err
	}
	if err := validateStringLen(ErrInvalidQSBQuery, "version", q.Version, MaxRefBytes); err != nil {
		return err
	}
	if strings.TrimSpace(q.Version) == "" || strings.TrimSpace(q.Version) != q.Version {
		return fmt.Errorf("%w: version must be non-empty and contain no surrounding whitespace", ErrInvalidQSBQuery)
	}
	return nil
}

// URL builds the fixed FHL qsb.php URL for the query.
func (q QSBQuery) URL() (*url.URL, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(qsbEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse FHL qsb endpoint: %w", err)
	}
	return q.urlForEndpoint(endpoint), nil
}

// qsbRefNormalizer maps variant characters qsb.php does not recognize to
// the form it expects. 啓 (U+5553) is a common variant of 啟 (U+555F,
// 啟示錄 abbreviation); qsb.php only accepts 啟. Other book abbreviations
// have no confirmed variant issue (e.g. 歷代志 abbreviation is 代上, so
// 歴/歷 normalization would not help), so the map stays minimal.
var qsbRefNormalizer = strings.NewReplacer("啓", "啟")

func (q QSBQuery) urlForEndpoint(endpoint *url.URL) *url.URL {
	u := *endpoint
	values := u.Query()
	values.Set("qstr", qsbRefNormalizer.Replace(q.Ref))
	values.Set("version", q.Version)
	u.RawQuery = values.Encode()
	return &u
}

// ValidateQSBResponse verifies the qsb.php success contract.
func ValidateQSBResponse(response QSBResponse) error {
	if response.Status != "success" {
		return fmt.Errorf("%w: got %q", ErrAPIStatus, response.Status)
	}
	if response.RecordCount < 0 || response.RecordCount != len(response.Records) {
		return fmt.Errorf("%w: record_count %d does not match %d records", ErrInvalidQSBResponse, response.RecordCount, len(response.Records))
	}
	for i, verse := range response.Records {
		if verse.Chinese == "" || verse.English == "" {
			return fmt.Errorf("%w: record %d: book abbreviation is empty", ErrInvalidQSBResponse, i)
		}
		if verse.Chapter < 1 || verse.Verse < 1 {
			return fmt.Errorf("%w: record %d: chapter and verse must be positive", ErrInvalidQSBResponse, i)
		}
		if verse.BibleText == "" {
			return fmt.Errorf("%w: record %d: %w", ErrInvalidQSBResponse, i, errors.New("bible_text is empty"))
		}
	}
	return nil
}
