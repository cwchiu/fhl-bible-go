package fhl

import (
	"fmt"
	"sort"
)

// AggregateMode selects how search matches are aggregated instead of
// returning the matching verses. Aggregation lets callers rank books or
// chapters by match count without pulling every matching verse into
// context.
type AggregateMode int

const (
	AggregateNone AggregateMode = iota
	AggregateByBook
	AggregateByChapter
	AggregateTopBooks
	AggregateTopChapters
)

// String returns the wire name of the aggregate mode.
func (m AggregateMode) String() string {
	switch m {
	case AggregateByBook:
		return "count_by_book"
	case AggregateByChapter:
		return "count_by_chapter"
	case AggregateTopBooks:
		return "top_books"
	case AggregateTopChapters:
		return "top_chapters"
	default:
		return ""
	}
}

// byChapter reports whether the mode groups by chapter (vs by book).
func (m AggregateMode) byChapter() bool {
	return m == AggregateByChapter || m == AggregateTopChapters
}

// topN returns how many groups to keep, or 0 for all groups.
func (o AggregateOptions) topN() int {
	if o.TopBooks > 0 {
		return o.TopBooks
	}
	return o.TopChapters
}

// AggregateOptions carries the mutually exclusive aggregate parameters
// shared by the search, apocrypha, and apostolic-fathers searches.
type AggregateOptions struct {
	CountByBook    bool // count matches per book
	CountByChapter bool // count matches per chapter
	TopBooks       int  // only the N books with the most matches; 0 = unset
	TopChapters    int  // only the N chapters with the most matches; 0 = unset
}

// Mode returns the selected aggregate mode, or AggregateNone.
func (o AggregateOptions) Mode() AggregateMode {
	switch {
	case o.CountByBook:
		return AggregateByBook
	case o.CountByChapter:
		return AggregateByChapter
	case o.TopBooks > 0:
		return AggregateTopBooks
	case o.TopChapters > 0:
		return AggregateTopChapters
	default:
		return AggregateNone
	}
}

// validate checks the aggregate options and their conflicts with the
// plain search parameters. wrap is the query's sentinel error.
func (o AggregateOptions) validate(wrap error, countOnly bool, limit, offset int) error {
	selected := 0
	for _, on := range []bool{o.CountByBook, o.CountByChapter, o.TopBooks != 0, o.TopChapters != 0} {
		if on {
			selected++
		}
	}
	if o.TopBooks < 0 || o.TopChapters < 0 {
		return fmt.Errorf("%w: top-books/top-chapters must be positive", wrap)
	}
	if o.TopBooks > MaxLimit || o.TopChapters > MaxLimit {
		return fmt.Errorf("%w: top-books/top-chapters must be at most %d", wrap, MaxLimit)
	}
	if selected > 1 {
		return fmt.Errorf("%w: aggregate modes (count-by-book, count-by-chapter, top-books, top-chapters) are mutually exclusive", wrap)
	}
	if selected == 1 {
		if countOnly {
			return fmt.Errorf("%w: aggregate modes cannot be combined with count-only", wrap)
		}
		if limit != 0 {
			return fmt.Errorf("%w: aggregate modes cannot be combined with limit", wrap)
		}
		if offset != 0 {
			return fmt.Errorf("%w: aggregate modes cannot be combined with offset", wrap)
		}
	}
	return nil
}

// AggregateCount is one group of an aggregate search result: a book (with
// Chapter nil) or one chapter of a book, and how many distinct verses in
// it matched.
type AggregateCount struct {
	BookID  int    `json:"book_id"`
	Engs    string `json:"engs"`
	Chinese string `json:"chineses"`
	Name    string `json:"name"`
	Chapter *int   `json:"chapter,omitempty"`
	Count   int    `json:"count"`
}

// SearchAggregate is the aggregate section of a search response. Counts
// are sorted by count descending, ties broken by book order then
// chapter, so rankings are stable. Top modes keep only the first N
// groups; the response total_count still covers all matches.
type SearchAggregate struct {
	Mode   string           `json:"mode"`
	Counts []AggregateCount `json:"counts"`
}

// aggregateBookRef identifies the book a search record belongs to.
type aggregateBookRef struct {
	id      int
	engs    string
	chinese string
	name    string
}

// aggregateRecords deduplicates records by (book, chapter, verse) and
// counts them per book or per chapter. It returns the aggregate, the
// exact total number of distinct matching verses, and whether top-N
// truncation dropped groups.
func aggregateRecords(records []SearchRec, options AggregateOptions, resolve func(SearchRec) aggregateBookRef) (*SearchAggregate, int, bool) {
	mode := options.Mode()
	seen := make(map[string]struct{}, len(records))
	groups := make(map[string]*AggregateCount)
	var order []*AggregateCount
	total := 0
	for _, rec := range records {
		book := resolve(rec)
		dedupeKey := fmt.Sprintf("%d|%s|%d|%d", book.id, book.engs, rec.Chapter, rec.Verse)
		if _, dup := seen[dedupeKey]; dup {
			continue
		}
		seen[dedupeKey] = struct{}{}
		total++

		groupKey := fmt.Sprintf("%d|%s", book.id, book.engs)
		if mode.byChapter() {
			groupKey = fmt.Sprintf("%d|%s|%d", book.id, book.engs, rec.Chapter)
		}
		group, ok := groups[groupKey]
		if !ok {
			group = &AggregateCount{
				BookID:  book.id,
				Engs:    book.engs,
				Chinese: book.chinese,
				Name:    book.name,
			}
			if mode.byChapter() {
				chapter := rec.Chapter
				group.Chapter = &chapter
			}
			groups[groupKey] = group
			order = append(order, group)
		}
		group.Count++
	}

	counts := make([]AggregateCount, 0, len(order))
	for _, group := range order {
		counts = append(counts, *group)
	}
	sort.SliceStable(counts, func(i, j int) bool {
		if counts[i].Count != counts[j].Count {
			return counts[i].Count > counts[j].Count
		}
		if counts[i].BookID != counts[j].BookID {
			return counts[i].BookID < counts[j].BookID
		}
		return chapterOf(counts[i]) < chapterOf(counts[j])
	})

	truncated := false
	if top := options.topN(); top > 0 && len(counts) > top {
		counts = counts[:top]
		truncated = true
	}
	if counts == nil {
		counts = []AggregateCount{}
	}
	return &SearchAggregate{Mode: mode.String(), Counts: counts}, total, truncated
}

func chapterOf(count AggregateCount) int {
	if count.Chapter == nil {
		return 0
	}
	return *count.Chapter
}

// canonicalChineseNames holds the full Chinese name of each canonical
// book by ID; AllBooks only carries the abbreviation.
var canonicalChineseNames = map[int]string{
	1: "創世記", 2: "出埃及記", 3: "利未記", 4: "民數記", 5: "申命記",
	6: "約書亞記", 7: "士師記", 8: "路得記", 9: "撒母耳記上", 10: "撒母耳記下",
	11: "列王紀上", 12: "列王紀下", 13: "歷代志上", 14: "歷代志下", 15: "以斯拉記",
	16: "尼希米記", 17: "以斯帖記", 18: "約伯記", 19: "詩篇", 20: "箴言",
	21: "傳道書", 22: "雅歌", 23: "以賽亞書", 24: "耶利米書", 25: "耶利米哀歌",
	26: "以西結書", 27: "但以理書", 28: "何西阿書", 29: "約珥書", 30: "阿摩司書",
	31: "俄巴底亞書", 32: "約拿書", 33: "彌迦書", 34: "那鴻書", 35: "哈巴谷書",
	36: "西番雅書", 37: "哈該書", 38: "撒迦利亞書", 39: "瑪拉基書", 40: "馬太福音",
	41: "馬可福音", 42: "路加福音", 43: "約翰福音", 44: "使徒行傳", 45: "羅馬書",
	46: "哥林多前書", 47: "哥林多後書", 48: "加拉太書", 49: "以弗所書", 50: "腓立比書",
	51: "歌羅西書", 52: "帖撒羅尼迦前書", 53: "帖撒羅尼迦後書", 54: "提摩太前書", 55: "提摩太後書",
	56: "提多書", 57: "腓利門書", 58: "希伯來書", 59: "雅各書", 60: "彼得前書",
	61: "彼得後書", 62: "約翰一書", 63: "約翰二書", 64: "約翰三書", 65: "猶大書",
	66: "啟示錄",
}

// resolveCanonicalBook maps an se.php record to its canonical book by
// Chinese abbreviation, falling back to engs (simplified output changes
// chineses but not engs). Unresolved records keep their raw names with
// ID 0 so aggregation never silently drops matches.
func resolveCanonicalBook(rec SearchRec) aggregateBookRef {
	for _, book := range AllBooks {
		if rec.Chinese == book.Chinese || rec.English == book.Engs {
			return aggregateBookRef{
				id:      book.ID,
				engs:    book.Engs,
				chinese: book.Chinese,
				name:    canonicalChineseNames[book.ID],
			}
		}
	}
	return aggregateBookRef{engs: rec.English, chinese: rec.Chinese, name: rec.Chinese}
}

func resolveApocryphaBook(rec SearchRec) aggregateBookRef {
	for _, book := range ApocryphaBooks {
		if rec.Chinese == book.Chinese || rec.English == book.Engs {
			return aggregateBookRef{
				id:      book.ID,
				engs:    book.Engs,
				chinese: book.Chinese,
				name:    book.Name,
			}
		}
	}
	return aggregateBookRef{engs: rec.English, chinese: rec.Chinese, name: rec.Chinese}
}

func resolveApostolicFathersBook(rec SearchRec) aggregateBookRef {
	for _, book := range ApostolicFathersBooks {
		if rec.Chinese == book.Name || rec.English == book.Engs {
			return aggregateBookRef{
				id:      book.ID,
				engs:    book.Engs,
				chinese: book.Name,
				name:    book.Name,
			}
		}
	}
	return aggregateBookRef{engs: rec.English, chinese: rec.Chinese, name: rec.Chinese}
}
