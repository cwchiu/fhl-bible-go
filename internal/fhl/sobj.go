package fhl

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const sobjEndpoint = "https://bible.fhl.net/json/sobj.php"

// SObjQuery contains the supported sobj.php (places/objects for a verse)
// request parameters. The book is sent as its FHL English abbreviation
// (engs), resolved from the 1-66 book ID via AllBooks.
type SObjQuery struct {
	Book    int    // 1-66; resolved to Engs internally
	Chapter int    // chapter number
	Verse   string // "", a single verse "2", a range "1-3", or a list "1,2"; empty = whole chapter
}

// SObjResponse is the successful response from FHL sobj.php. Unlike most
// FHL endpoints it may omit the status field; when present it must be
// "success".
type SObjResponse struct {
	Status      string      `json:"status,omitempty"`
	RecordCount FlexibleInt `json:"record_count"`
	Records     []PlaceRec  `json:"record"`
}

// PlaceRec is one place or object from a sobj.php response. ObjPath holds
// the coordinates verbatim: a single "lat,lon" point for a site, a
// multi-point polyline for rivers/routes (OType 1), a polygon outline
// (OType 2), or an empty string for objects without coordinates.
// HSNum/GSNum (original-language numbers) and Related are kept as raw
// JSON because upstream types for them vary (number, string, or null);
// keeping them raw preserves them exactly in JSON output. Upstream also
// repeats the related key twice in each record; encoding/json keeps the
// last value, which is tolerated.
type PlaceRec struct {
	ID         FlexibleInt     `json:"id"`
	EName      string          `json:"ename"`  // English name
	MName      string          `json:"mname"`  // modern name
	CName      string          `json:"cname"`  // 和合本 name
	C1Name     string          `json:"c1name"` // 新標點和合本 name
	C2Name     string          `json:"c2name"` // 現代中文譯本 name
	HSNum      json.RawMessage `json:"hsnum,omitempty"`
	GSNum      json.RawMessage `json:"gsnum,omitempty"`
	OType      FlexibleInt     `json:"otype"` // 0 point, 1 polyline, 2 polygon
	ObjPath    string          `json:"objpath"`
	Other      string          `json:"other"`       // alias
	Remark     string          `json:"remark"`      // remark
	Exp5       string          `json:"exp5"`        // description
	IsSite     FlexibleInt     `json:"is_site"`     // 1 = place, 0 = object
	HasCollect FlexibleInt     `json:"has_collect"` // 1 = has photos/media
	Related    json.RawMessage `json:"related,omitempty"`
	DetailURL  string          `json:"detail_url,omitempty"` // derived deep link to detail page (photos/descriptions)
}

// FlexibleInt is an integer that upstream may send as a JSON number or a
// numeric string (sobj.php returns id/otype/is_site/has_collect as
// strings). It marshals back as a JSON number. Null decodes as 0.
type FlexibleInt int

// UnmarshalJSON accepts a JSON number, numeric string, boolean, or null.
func (n *FlexibleInt) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*n = 0
		return nil
	}
	var number int
	if err := json.Unmarshal(data, &number); err == nil {
		*n = FlexibleInt(number)
		return nil
	}
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		if text == "" {
			*n = 0
			return nil
		}
		parsed, err := strconv.Atoi(strings.TrimSpace(text))
		if err != nil {
			return fmt.Errorf("invalid integer string %q", text)
		}
		*n = FlexibleInt(parsed)
		return nil
	}
	var boolean bool
	if err := json.Unmarshal(data, &boolean); err == nil {
		if boolean {
			*n = 1
		} else {
			*n = 0
		}
		return nil
	}
	return fmt.Errorf("invalid integer value %s", data)
}

// MarshalJSON emits the value as a JSON number.
func (n FlexibleInt) MarshalJSON() ([]byte, error) {
	return []byte(strconv.Itoa(int(n))), nil
}

// Validate verifies that the query can be safely sent to sobj.php.
func (q SObjQuery) Validate() error {
	if q.Book < 1 || q.Book > 66 {
		return fmt.Errorf("%w: book must be between 1 and 66", ErrInvalidPlacesQuery)
	}
	if q.Chapter < 1 {
		return fmt.Errorf("%w: chapter must be positive", ErrInvalidPlacesQuery)
	}
	return validatePlacesVerse(q.Verse)
}

// validatePlacesVerse accepts "", a single verse, an ascending range, a
// comma-separated list, or a combination such as "1-3,5".
func validatePlacesVerse(verse string) error {
	if err := validateStringLen(ErrInvalidPlacesQuery, "verse", verse, MaxRefBytes); err != nil {
		return err
	}
	if verse == "" {
		return nil
	}
	if strings.TrimSpace(verse) != verse {
		return fmt.Errorf("%w: verse must not contain surrounding whitespace", ErrInvalidPlacesQuery)
	}
	for _, term := range strings.Split(verse, ",") {
		parts := strings.Split(term, "-")
		if len(parts) > 2 {
			return fmt.Errorf("%w: verse must be a verse, range, or list like 2, 1-3, or 1,2", ErrInvalidPlacesQuery)
		}
		numbers := make([]int, len(parts))
		for i, part := range parts {
			n, err := strconv.Atoi(part)
			if err != nil || n < 1 || strconv.Itoa(n) != part {
				return fmt.Errorf("%w: verse must be a positive verse number, range, or list like 2, 1-3, or 1,2", ErrInvalidPlacesQuery)
			}
			numbers[i] = n
		}
		if len(numbers) == 2 && numbers[0] > numbers[1] {
			return fmt.Errorf("%w: verse range start must not exceed end", ErrInvalidPlacesQuery)
		}
	}
	return nil
}

// URL builds the sobj.php URL for the query.
func (q SObjQuery) URL() (*url.URL, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(sobjEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse FHL sobj endpoint: %w", err)
	}
	return q.urlForEndpoint(endpoint), nil
}

func (q SObjQuery) urlForEndpoint(endpoint *url.URL) *url.URL {
	u := *endpoint
	values := u.Query()
	values.Set("engs", AllBooks[q.Book-1].Engs)
	values.Set("chap", strconv.Itoa(q.Chapter))
	if q.Verse != "" {
		values.Set("sec", q.Verse)
	}
	u.RawQuery = values.Encode()
	return &u
}

// ValidateSObjResponse verifies the sobj.php success contract. An empty
// result (record_count 0) is valid: some verses have no places/objects.
func ValidateSObjResponse(response SObjResponse) error {
	if response.Status != "" && response.Status != "success" {
		return fmt.Errorf("%w: got %q", ErrAPIStatus, response.Status)
	}
	if response.RecordCount < 0 || int(response.RecordCount) != len(response.Records) {
		return fmt.Errorf("%w: record_count %d does not match %d records",
			ErrInvalidSObjResponse, response.RecordCount, len(response.Records))
	}
	return nil
}
