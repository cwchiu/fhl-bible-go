package fhl

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const sdictEndpoint = "https://bible.fhl.net/new/sdict.php"

// DictKeywordQuery contains the supported sdict.php form parameters.
// sdict.php is an HTML page (no JSON API): it reverse-looks-up dictionary
// entries by keyword.
type DictKeywordQuery struct {
	Testament int    // DictNT or DictOT
	Keyword   string // keyword to search in dictionary text
}

// DictKeywordEntry is one reverse-lookup result row.
type DictKeywordEntry struct {
	SN      string `json:"sn"`      // zero-padded Strong's number, e.g. "00026"
	Summary string `json:"summary"` // transliteration + explanation summary
}

// DictKeywordSection is one dictionary section of an sdict.php response.
// Only the 信望愛中文 and 英文 sections are kept; the 浸宣中文 section is
// licensed for the FHL site only and is always discarded.
type DictKeywordSection struct {
	Source  string             `json:"source"` // "fhl-zh" or "en"
	Name    string             `json:"name"`   // display name, e.g. 信望愛中文新約字典
	Total   int                `json:"total"`  // count reported by sdict.php
	Entries []DictKeywordEntry `json:"entries"`
}

// DictKeywordResponse is the parsed sdict.php result.
type DictKeywordResponse struct {
	Testament int                  `json:"testament"` // DictNT or DictOT
	Keyword   string               `json:"keyword"`
	Sections  []DictKeywordSection `json:"sections"`
}

// Validate verifies that the query can be safely sent to sdict.php.
func (q DictKeywordQuery) Validate() error {
	if q.Testament != DictNT && q.Testament != DictOT {
		return fmt.Errorf("%w: testament must be 0 (nt) or 1 (ot)", ErrInvalidDictKeywordQuery)
	}
	if strings.TrimSpace(q.Keyword) == "" {
		return fmt.Errorf("%w: keyword is required", ErrInvalidDictKeywordQuery)
	}
	return validateStringLen(ErrInvalidDictKeywordQuery, "keyword", q.Keyword, MaxQueryBytes)
}

// Form builds the sdict.php POST form values for the query.
func (q DictKeywordQuery) Form() (url.Values, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	return url.Values{
		"N":       {strconv.Itoa(q.Testament)},
		"keyword": {q.Keyword},
	}, nil
}

var (
	// Section header, e.g. 信望愛中文新約字典 62 筆<br/><table border=1>
	sdictSectionRe = regexp.MustCompile(`([^<>\s]+字典)\s+(\d+)\s*筆`)
	// Result row: number link cell + summary cell.
	sdictRowRe = regexp.MustCompile(`(?s)<tr><td align=center><a href="s\.php\?N=\d+&k=(\d+)">\d+</a></td><td>(.*?)</td></tr>`)
	sdictTagRe = regexp.MustCompile(`<[^>]+>`)
)

// ParseDictKeywordHTML parses an sdict.php HTML response, keeping only the
// 信望愛中文 and 英文 sections. The 浸宣中文 section is licensed for the
// FHL site only and is discarded. A response with no recognizable section
// header is a format error; empty sections (0 筆) are valid.
func ParseDictKeywordHTML(body []byte, query DictKeywordQuery) (DictKeywordResponse, error) {
	text := string(body)
	headers := sdictSectionRe.FindAllStringSubmatchIndex(text, -1)
	if len(headers) == 0 {
		return DictKeywordResponse{}, fmt.Errorf("%w: no dictionary section found in sdict response", ErrInvalidSDictResponse)
	}
	result := DictKeywordResponse{Testament: query.Testament, Keyword: query.Keyword}
	for i, h := range headers {
		name := text[h[2]:h[3]]
		total, err := strconv.Atoi(text[h[4]:h[5]])
		if err != nil {
			return DictKeywordResponse{}, fmt.Errorf("%w: section %q count: %w", ErrInvalidSDictResponse, name, err)
		}
		var source string
		switch {
		case strings.HasPrefix(name, "信望愛中文"):
			source = "fhl-zh"
		case strings.HasPrefix(name, "英文"):
			source = "en"
		default:
			// 浸宣中文 (licensed for FHL site only) and any unknown
			// section are discarded, never output.
			continue
		}
		end := len(text)
		if i+1 < len(headers) {
			end = headers[i+1][0]
		}
		section := DictKeywordSection{Source: source, Name: name, Total: total, Entries: []DictKeywordEntry{}}
		for _, row := range sdictRowRe.FindAllStringSubmatch(text[h[1]:end], -1) {
			summary := strings.TrimSpace(html.UnescapeString(sdictTagRe.ReplaceAllString(row[2], "")))
			summary = strings.Join(strings.Fields(summary), " ")
			section.Entries = append(section.Entries, DictKeywordEntry{SN: row[1], Summary: summary})
		}
		if len(section.Entries) != total {
			return DictKeywordResponse{}, fmt.Errorf("%w: section %q reports %d entries but %d rows parsed",
				ErrInvalidSDictResponse, name, total, len(section.Entries))
		}
		result.Sections = append(result.Sections, section)
	}
	if len(result.Sections) == 0 {
		return DictKeywordResponse{}, fmt.Errorf("%w: no supported dictionary section in sdict response", ErrInvalidSDictResponse)
	}
	return result, nil
}
