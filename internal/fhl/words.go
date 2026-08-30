package fhl

import (
	"fmt"
	"net/url"
	"strconv"
)

const qpEndpoint = "https://bible.fhl.net/json/qp.php"

// QPQuery contains the supported qp.php request parameters.
type QPQuery struct {
	Book       int  // 1-66; resolved to Engs internally
	Chapter    int  // positive
	Verse      int  // positive (qp.php requires a specific verse)
	Simplified bool // false=traditional (gb=0), true=simplified (gb=1)
}

// QPResponse is the documented successful response from FHL qp.php.
type QPResponse struct {
	Status      string    `json:"status"`
	RecordCount int       `json:"record_count"`
	N           int       `json:"N"` // 0=NT, 1=OT
	Records     []WordRec `json:"record"`
	Previous    *QPNavRef `json:"prev"`
	Next        *QPNavRef `json:"next"`
}

// WordRec is one record from a qp.php response.
// When WordIndex (wid) is 0 it is the verse summary; wid >= 1 are individual
// word analyses. Fields sn, pro, wform, and orig are absent for the summary
// record; chineses and chinesef are absent for word records.
type WordRec struct {
	ID        int    `json:"id"`
	English   string `json:"engs"`
	Chapter   int    `json:"chap"`
	Verse     int    `json:"sec"`
	WordIndex int    `json:"wid"`
	Word      string `json:"word"`
	StrongNum string `json:"sn"`
	ProType   string `json:"pro"`
	WordForm  string `json:"wform"`
	Original  string `json:"orig"`
	Explain   string `json:"exp"`
	ChineseS  string `json:"chineses"`
	ChineseF  string `json:"chinesef"`
	Remark    string `json:"remark"`
}

// QPNavRef is the navigation reference in qp.php prev/next.
type QPNavRef struct {
	Chinese string `json:"chineses"`
	English string `json:"engs"`
	Chapter int    `json:"chap"`
	Verse   int    `json:"sec"`
}

// Validate verifies that the query can be safely sent to qp.php.
func (q QPQuery) Validate() error {
	if q.Book < 1 || q.Book > 66 {
		return fmt.Errorf("%w: book must be between 1 and 66", ErrInvalidWordsQuery)
	}
	if q.Chapter < 1 {
		return fmt.Errorf("%w: chapter must be positive", ErrInvalidWordsQuery)
	}
	if q.Verse < 1 {
		return fmt.Errorf("%w: verse must be positive (qp.php requires a specific verse)", ErrInvalidWordsQuery)
	}
	return nil
}

// URL builds the qp.php URL for the query.
func (q QPQuery) URL() (*url.URL, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(qpEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse FHL qp endpoint: %w", err)
	}
	return q.urlForEndpoint(endpoint), nil
}

func (q QPQuery) urlForEndpoint(endpoint *url.URL) *url.URL {
	u := *endpoint
	values := u.Query()
	values.Set("engs", AllBooks[q.Book-1].Engs)
	values.Set("chap", strconv.Itoa(q.Chapter))
	values.Set("sec", strconv.Itoa(q.Verse))
	values.Set("gb", boolParameter(q.Simplified))
	u.RawQuery = values.Encode()
	return &u
}

// ValidateQPResponse verifies the documented qp.php success contract.
func ValidateQPResponse(response QPResponse) error {
	if response.Status != "success" {
		return fmt.Errorf("%w: got %q", ErrAPIStatus, response.Status)
	}
	if response.RecordCount < 0 || response.RecordCount != len(response.Records) {
		return fmt.Errorf("%w: record_count %d does not match %d records",
			ErrInvalidQPResponse, response.RecordCount, len(response.Records))
	}
	for i, rec := range response.Records {
		if rec.Word == "" {
			return fmt.Errorf("%w: record %d (wid=%d): word is empty", ErrInvalidQPResponse, i, rec.WordIndex)
		}
	}
	return nil
}
