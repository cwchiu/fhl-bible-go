package fhl

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

const flashEndpoint = "https://bible.fhl.net/new/flash.php"

// MaxDictTop is the largest supported frequency-list size. flash.php
// returns an empty page for num above ~1000 instead of truncating, so
// larger requests are rejected client-side.
const MaxDictTop = 1000

// DefaultDictTop is the default frequency-list size.
const DefaultDictTop = 200

// DictTopQuery contains the supported flash.php parameters. flash.php is
// an HTML page (no JSON API): it lists the most frequent original-language
// words in the New or Old Testament.
type DictTopQuery struct {
	Testament int // DictNT or DictOT
	Top       int // number of words, 1..MaxDictTop
}

// DictTopEntry is one frequency-list row.
type DictTopEntry struct {
	Rank  int    `json:"rank"`
	Word  string `json:"word"`  // original-language word
	Gloss string `json:"gloss"` // Chinese gloss
	Count int    `json:"count"` // occurrences in the testament
}

// DictTopResponse is the parsed flash.php result.
type DictTopResponse struct {
	Testament int            `json:"testament"` // DictNT or DictOT
	Top       int            `json:"top"`
	Entries   []DictTopEntry `json:"entries"`
}

// Validate verifies that the query can be safely sent to flash.php.
func (q DictTopQuery) Validate() error {
	if q.Testament != DictNT && q.Testament != DictOT {
		return fmt.Errorf("%w: testament must be 0 (nt) or 1 (ot)", ErrInvalidDictTopQuery)
	}
	if q.Top < 1 || q.Top > MaxDictTop {
		return fmt.Errorf("%w: top must be between 1 and %d (flash.php returns an empty page above %d)",
			ErrInvalidDictTopQuery, MaxDictTop, MaxDictTop)
	}
	return nil
}

// URL builds the flash.php GET URL for the query. graph=2 selects the
// built-in-font text rendering.
func (q DictTopQuery) URL() (string, error) {
	if err := q.Validate(); err != nil {
		return "", err
	}
	values := url.Values{
		"graph":   {"2"},
		"version": {strconv.Itoa(q.Testament)},
		"num":     {strconv.Itoa(q.Top)},
	}
	return flashEndpoint + "?" + values.Encode(), nil
}

var (
	// One entry: <div class="orig">ὁ ἡ τό 視情況翻譯… &nbsp;出現 20067 次</div>
	flashRowRe = regexp.MustCompile(`(?s)<div class="orig">(.*?)</div>`)
	flashTagRe = regexp.MustCompile(`<[^>]+>`)
)

// ParseDictTopHTML parses a flash.php HTML response. A response with no
// recognizable entry rows (e.g. the empty page flash.php returns for
// oversized num) is a format error.
func ParseDictTopHTML(body []byte, query DictTopQuery) (DictTopResponse, error) {
	rows := flashRowRe.FindAllStringSubmatch(string(body), -1)
	if len(rows) == 0 {
		return DictTopResponse{}, fmt.Errorf("%w: no word entries found in flash response", ErrInvalidFlashResponse)
	}
	result := DictTopResponse{Testament: query.Testament, Top: query.Top, Entries: []DictTopEntry{}}
	for i, row := range rows {
		text := strings.TrimSpace(html.UnescapeString(flashTagRe.ReplaceAllString(row[1], "")))
		text = strings.Join(strings.Fields(text), " ")
		entry, err := parseFlashRow(text)
		if err != nil {
			return DictTopResponse{}, fmt.Errorf("%w: row %d: %w", ErrInvalidFlashResponse, i+1, err)
		}
		entry.Rank = i + 1
		result.Entries = append(result.Entries, entry)
	}
	return result, nil
}

// parseFlashRow splits "WORD GLOSS 出現 N 次". The word may contain
// spaces (ὁ ἡ τό); the gloss starts at the first CJK character.
func parseFlashRow(text string) (DictTopEntry, error) {
	idx := strings.LastIndex(text, "出現 ")
	if idx < 0 {
		return DictTopEntry{}, fmt.Errorf("missing occurrence count in %q", text)
	}
	rest := strings.TrimSpace(text[idx+len("出現 "):])
	countText, ok := strings.CutSuffix(rest, " 次")
	if !ok {
		return DictTopEntry{}, fmt.Errorf("missing 次 suffix in %q", text)
	}
	count, err := strconv.Atoi(strings.TrimSpace(countText))
	if err != nil {
		return DictTopEntry{}, fmt.Errorf("occurrence count: %w", err)
	}
	head := strings.TrimSpace(text[:idx])
	word, gloss := head, ""
	for i, r := range head {
		if unicode.Is(unicode.Han, r) {
			word = strings.TrimSpace(head[:i])
			gloss = strings.TrimSpace(head[i:])
			break
		}
	}
	if word == "" {
		return DictTopEntry{}, fmt.Errorf("missing word in %q", text)
	}
	return DictTopEntry{Word: word, Gloss: gloss, Count: count}, nil
}
