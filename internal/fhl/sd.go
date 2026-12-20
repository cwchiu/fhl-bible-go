package fhl

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const sdEndpoint = "https://bible.fhl.net/json/sd.php"

// Dictionary testaments for the sd.php N parameter.
const (
	DictNT = 0 // 新約希臘文
	DictOT = 1 // 舊約希伯來文
)

// SDQuery contains the supported sd.php request parameters.
type SDQuery struct {
	Testament  int  // DictNT or DictOT
	SN         int  // Strong's number, positive
	Simplified bool // false=traditional (gb=0), true=simplified (gb=1)
}

// SDResponse is the documented successful response from FHL sd.php.
// A record_count of 0 means no dictionary entry was found.
type SDResponse struct {
	Status      string    `json:"status"`
	RecordCount int       `json:"record_count"`
	Records     []DictRec `json:"record,omitempty"`
}

// DictRec is one original-language dictionary entry from an sd.php response.
type DictRec struct {
	SN        string     `json:"sn"`        // zero-padded Strong's number, e.g. "00026"
	DicText   string     `json:"dic_text"`  // Chinese dictionary text
	EDicText  string     `json:"edic_text"` // English dictionary text
	DicType   int        `json:"dic_type"`  // 0=NT, 1=OT
	Original  string     `json:"orig"`      // original-language word
	SameWords []SameWord `json:"same,omitempty"`
}

// SameWord is a cognate word related to a dictionary entry. Same-word data
// is currently available for the New Testament only.
type SameWord struct {
	Word    string `json:"word"`
	CSN     string `json:"csn"`  // zero-padded Strong's number
	CCount  string `json:"ccnt"` // occurrence count, as a string
	Explain string `json:"cexp"` // Chinese explanation
}

// Validate verifies that the query can be safely sent to sd.php.
func (q SDQuery) Validate() error {
	if q.Testament != DictNT && q.Testament != DictOT {
		return fmt.Errorf("%w: testament must be 0 (nt) or 1 (ot)", ErrInvalidDictQuery)
	}
	if q.SN < 1 {
		return fmt.Errorf("%w: sn must be a positive Strong's number", ErrInvalidDictQuery)
	}
	return nil
}

// URL builds the sd.php URL for the query.
func (q SDQuery) URL() (*url.URL, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(sdEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse FHL sd endpoint: %w", err)
	}
	return q.urlForEndpoint(endpoint), nil
}

func (q SDQuery) urlForEndpoint(endpoint *url.URL) *url.URL {
	u := *endpoint
	values := u.Query()
	values.Set("N", strconv.Itoa(q.Testament))
	values.Set("k", strconv.Itoa(q.SN))
	values.Set("gb", boolParameter(q.Simplified))
	u.RawQuery = values.Encode()
	return &u
}

// ValidateSDResponse verifies the documented sd.php success contract.
// An empty result (record_count 0) is valid and means "not found".
func ValidateSDResponse(response SDResponse, query SDQuery) error {
	if response.Status != "success" {
		return fmt.Errorf("%w: got %q", ErrAPIStatus, response.Status)
	}
	if response.RecordCount < 0 || response.RecordCount != len(response.Records) {
		return fmt.Errorf("%w: record_count %d does not match %d records",
			ErrInvalidSDResponse, response.RecordCount, len(response.Records))
	}
	for i, rec := range response.Records {
		if rec.SN == "" {
			return fmt.Errorf("%w: record %d: sn is empty", ErrInvalidSDResponse, i)
		}
		if rec.DicText == "" && rec.EDicText == "" {
			return fmt.Errorf("%w: record %d: dic_text and edic_text are both empty", ErrInvalidSDResponse, i)
		}
		if rec.DicType != DictNT && rec.DicType != DictOT {
			return fmt.Errorf("%w: record %d: dic_type %d is not 0 (nt) or 1 (ot)", ErrInvalidSDResponse, i, rec.DicType)
		}
		if rec.DicType != query.Testament {
			return fmt.Errorf("%w: record %d: dic_type %d does not match query testament %d",
				ErrInvalidSDResponse, i, rec.DicType, query.Testament)
		}
		for j, same := range rec.SameWords {
			if same.Word == "" || same.CSN == "" {
				return fmt.Errorf("%w: record %d same %d: word/csn is empty", ErrInvalidSDResponse, i, j)
			}
		}
	}
	return nil
}

// ParseStrongRef parses a Strong's number reference: "G26" (New Testament
// Greek), "H26" (Old Testament Hebrew), or a bare number "26". Prefixes are
// case-insensitive. It returns the testament (DictNT/DictOT; DictNT for a
// bare number), the numeric part, and whether an explicit G/H prefix was
// given. The same number exists in both testaments (G26 agape vs H26
// Abigail), so callers should prefer the prefixed form.
func ParseStrongRef(ref string) (testament, sn int, prefixed bool, err error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return 0, 0, false, fmt.Errorf("%w: sn is required (e.g. G26 or H26)", ErrInvalidDictQuery)
	}
	testament = DictNT
	digits := ref
	switch ref[0] {
	case 'G', 'g':
		prefixed, digits = true, ref[1:]
	case 'H', 'h':
		testament, prefixed, digits = DictOT, true, ref[1:]
	}
	n, convErr := strconv.Atoi(digits)
	if convErr != nil || n < 1 || strconv.Itoa(n) != digits {
		return 0, 0, false, fmt.Errorf("%w: sn %q is not a valid Strong's number (use G26, H26, or a positive number)", ErrInvalidDictQuery, ref)
	}
	return testament, n, prefixed, nil
}
