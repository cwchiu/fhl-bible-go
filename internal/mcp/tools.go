package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
	"github.com/cwchiu/fhl-bible-go/internal/output"
)

// Dependencies holds the fetchers and per-request timeout for the MCP server.
type Dependencies struct {
	Fetcher                 fhl.Fetcher
	CommentaryFetcher       fhl.CommentaryFetcher
	WordAnalysisFetcher     fhl.WordAnalysisFetcher
	SearchFetcher           fhl.SearchFetcher
	DictFetcher             fhl.DictFetcher
	DictKeywordFetcher      fhl.DictKeywordFetcher
	DictTopFetcher          fhl.DictTopFetcher
	CommentarySearchFetcher fhl.CommentarySearchFetcher
	TopicFetcher            fhl.TopicFetcher
	ReferenceFetcher        fhl.ReferenceFetcher
	ApocryphaFetcher        fhl.ApocryphaFetcher
	ApostolicFathersFetcher fhl.ApostolicFathersFetcher
	PlacesFetcher           fhl.PlacesFetcher
	Timeout                 time.Duration
}

// textContent is an MCP content item of type "text".
type textContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// tool describes an MCP tool with its JSON Schema for client discovery.
type tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type toolSet struct {
	deps Dependencies
}

func newToolSet(deps Dependencies) *toolSet {
	return &toolSet{deps: deps}
}

// ToolNames returns the name of every MCP tool this server exposes, in list
// order. It exists for the CLI/MCP parity guard test in internal/app.
func ToolNames() []string {
	tools := newToolSet(Dependencies{}).list()
	names := make([]string, len(tools))
	for i, t := range tools {
		names[i] = t.Name
	}
	return names
}

func (ts *toolSet) list() []tool {
	return []tool{
		{
			Name:        "verse",
			Description: "Fetch Bible verses from FHL. Either give book+chapter (qb.php) or a reference string ref like \"約 3:16\" / \"John 3:16-18\" (qsb.php); ref cannot combine with book/chapter/verse/strong/simplified (simplified Chinese not supported for ref). Chinese full names and English abbreviations are not supported in ref. Returns verse text.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"book":       map[string]any{"type": "integer", "description": "Bible book ID 1-66 (1=Genesis, 66=Revelation)"},
					"chapter":    map[string]any{"type": "integer", "description": "Chapter number (required)"},
					"verse":      map[string]any{"type": "string", "description": "Verse expression: '1', '1-5', '1,5,6' (omit for whole chapter)"},
					"version":    versionSchema(),
					"simplified": map[string]any{"type": "boolean", "description": "Use simplified Chinese (default false = traditional)"},
					"strong":     map[string]any{"type": "boolean", "description": "Include Strong's numbers (not with ref)"},
					"ref":        map[string]any{"type": "string", "description": "Reference string, e.g. '約 3:16' or 'John 3:16-18'; mutually exclusive with book/chapter/verse"},
				},
			},
		},
		{
			Name:        "books",
			Description: "List all 66 Bible book IDs with English abbreviations and Chinese names.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "commentary",
			Description: "Fetch Bible commentary for a verse from FHL sc.php. Returns commentary text. Multiple sources can be compared in one call: pass sources as an array, e.g. [1,2,3,4] (4 = 串珠 cross-references); omitting sources returns only the default source 3 (信望愛站註釋), so pass sources explicitly for multi-source comparison. Set list_sources=true to list the 7 valid commentary source IDs instead; book/chapter are required unless list_sources is true.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"book":         map[string]any{"type": "integer", "description": "Bible book ID 1-66 (required unless list_sources)"},
					"chapter":      map[string]any{"type": "integer", "description": "Chapter number (required unless list_sources)"},
					"verse":        map[string]any{"type": "integer", "description": "Verse number (0 = whole chapter section, default 0)"},
					"sources":      map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "description": "Commentary source IDs; pass multiple to compare in one call, e.g. [1,2,3,4] (4 = 串珠); omit for default source 3 only (信望愛站註釋); list_sources=true lists all 7"},
					"list_sources": map[string]any{"type": "boolean", "description": "List valid commentary sources and return; cannot combine with book/chapter/verse/sources"},
					"simplified":   map[string]any{"type": "boolean", "description": "Use simplified Chinese"},
				},
			},
		},
		{
			Name:        "words",
			Description: "Fetch original-language word analysis for a Bible verse from FHL qp.php. Shows Strong's numbers, grammatical form, and meanings.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"book":       map[string]any{"type": "integer", "description": "Bible book ID 1-66"},
					"chapter":    map[string]any{"type": "integer", "description": "Chapter number"},
					"verse":      map[string]any{"type": "integer", "description": "Verse number (required, must be ≥1)"},
					"simplified": map[string]any{"type": "boolean", "description": "Use simplified Chinese"},
				},
				"required": []string{"book", "chapter", "verse"},
			},
		},
		{
			Name:        "search",
			Description: "Search Bible verses by keyword or Strong's number via FHL se.php. Returns JSON with record_count (records in this page), total_count (exact total matches), offset, limit, has_more, truncated, and matching verses. Pagination contract: limit defaults to 100; limit=0 returns all matches via auto-pagination (cap 20000); offset is 0-based; records are in stable canonical (book/chapter/verse) order, one record per distinct verse (deduplicated). count_only returns only the exact total_count with count_method=distinct_bible_verse and truncated=false, and works over 500 matches. A bounded page that may not be the last costs one extra upstream count request. Aggregate modes (count_by_book, count_by_chapter, top_books, top_chapters; mutually exclusive, no count_only/limit/offset) return per-book/per-chapter match counts with total_count instead of verses — use them for ranking questions instead of fetching every matching verse.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query":            map[string]any{"type": "string", "description": "Search keyword, or a positive Strong's number when orig is greek/hebrew (required)"},
					"orig":             map[string]any{"type": "string", "description": "Search mode (default keyword)", "enum": []string{"keyword", "greek", "hebrew"}},
					"version":          versionSchema(),
					"range":            map[string]any{"type": "string", "description": "Search range (default all); conflicts with from_book/to_book", "enum": []string{"all", "nt", "ot"}},
					"from_book":        map[string]any{"type": "integer", "description": "First book ID 1-66 (must be used with to_book)"},
					"to_book":          map[string]any{"type": "integer", "description": "Last book ID 1-66 (must be used with from_book)"},
					"limit":            map[string]any{"type": "integer", "description": "Maximum records to return (default 100; 0 = all matches via auto-pagination, cap 20000)"},
					"offset":           map[string]any{"type": "integer", "description": "Records to skip, 0-based (default 0)"},
					"count_only":       map[string]any{"type": "boolean", "description": "Return only the exact total_count (distinct verses), with count_method and truncated=false"},
					"index_only":       map[string]any{"type": "boolean", "description": "Return references without verse text"},
					"count_by_book":    map[string]any{"type": "boolean", "description": "Aggregate: count matches per book instead of returning verses (ranking without fetching full text); mutually exclusive with count_only/limit/offset and other aggregate modes"},
					"count_by_chapter": map[string]any{"type": "boolean", "description": "Aggregate: count matches per chapter instead of returning verses"},
					"top_books":        map[string]any{"type": "integer", "description": "Aggregate: only the N books with the most matches"},
					"top_chapters":     map[string]any{"type": "integer", "description": "Aggregate: only the N chapters with the most matches"},
					"simplified":       map[string]any{"type": "boolean", "description": "Use simplified Chinese"},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "dict",
			Description: "Fetch an original-language dictionary entry from FHL sd.php by Strong's number, or reverse-lookup entries by keyword (keyword, mutually exclusive with sn/top; traditional Chinese or English, no simplified), or list the most frequent original-language words (top, 1-1000, mutually exclusive with sn/keyword). Keyword results include 信望愛中文 and English dictionary sections only. Use G prefix for New Testament Greek (G26) and H prefix for Old Testament Hebrew (H26); the same number exists in both testaments (G26 agape vs H26 Abigail). Returns Chinese/English dictionary text and cognate words as JSON.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"sn":         map[string]any{"type": []string{"string", "integer"}, "description": "Strong's number: 'G26' (NT Greek) or 'H26' (OT Hebrew) preferred; a bare number uses testament"},
					"testament":  map[string]any{"type": "string", "enum": []string{"nt", "ot"}, "description": "For bare sn numbers only: nt = Greek (default), ot = Hebrew. Must not conflict with a G/H prefix"},
					"simplified": map[string]any{"type": "boolean", "description": "Use simplified Chinese (sn mode only)"},
					"keyword":    map[string]any{"type": "string", "description": "Reverse-lookup entries by keyword, e.g. 愛 or love (mutually exclusive with sn)"},
					"limit":      map[string]any{"type": "integer", "description": "Maximum entries per dictionary section for keyword mode, 0-500 (default 50; 0 = all)"},
					"top":        map[string]any{"type": "integer", "description": "List the N most frequent original-language words for testament (1-1000, e.g. 200; mutually exclusive with sn/keyword)"},
				},
			},
		},
		{
			Name:        "commentary_search",
			Description: "Search commentary text by keyword via FHL ssc.php. Returns JSON {total, offset, limit, record} with match locations only (no commentary text); fetch the full text with the commentary tool using book/chapter/verse and the record tag as source. By default only source 3 (信望愛站註釋) is searched.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query":      map[string]any{"type": "string", "description": "Keyword to search in commentary text (required)"},
					"sources":    map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "description": "Commentary source IDs (default [3] = 信望愛站註釋)"},
					"limit":      map[string]any{"type": "integer", "description": "Maximum records to return, 0-500 (default 50; 0 = all matches)"},
					"offset":     map[string]any{"type": "integer", "description": "Records to skip (default 0)"},
					"simplified": map[string]any{"type": "boolean", "description": "Use simplified Chinese"},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "topic",
			Description: "Look up topical Bible study entries (Torrey/Nave) via FHL st.php. Pick exactly one mode: query (keyword substring match on topic names), id (numeric topic ID), or list=true (browse the topic index). By default only torrey-zh (Torrey 中譯) is searched; book=all searches all four books. Returns JSON {total, offset, limit, record}; an empty keyword search adds a hint field (try book=all, or the topic may not exist in the index); outline text embeds verse references like #來 11:1|.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query":      map[string]any{"type": "string", "description": "Keyword matched against topic names (substring)"},
					"book":       map[string]any{"type": "string", "description": "Topic book (default torrey-zh; all = all four books)", "enum": []string{"torrey-en", "naves-en", "torrey-zh", "naves-zh", "all"}},
					"id":         map[string]any{"type": "integer", "description": "Numeric topic ID (e.g. 191)"},
					"list":       map[string]any{"type": "boolean", "description": "List the topic index of the selected book"},
					"limit":      map[string]any{"type": "integer", "description": "Maximum records to return, 0-500 (default 10, or all with list; 0 = all matches)"},
					"offset":     map[string]any{"type": "integer", "description": "Records to skip (default 0)"},
					"index_only": map[string]any{"type": "boolean", "description": "Return id/topic/book only, without outline text"},
					"count_only": map[string]any{"type": "boolean", "description": "Return only the total match count"},
					"simplified": map[string]any{"type": "boolean", "description": "Use simplified Chinese"},
				},
			},
		},
		{
			Name:        "apocrypha",
			Description: "Read or search apocrypha （次經） verses via FHL qsub.php/sesub.php. Pick exactly one mode: list_books=true (the 15 books), book with chapter (read; verse '1' or '1-5', omit for the whole chapter), or query (keyword search). Versions: c1933 (default) or chdc (HTML markup stripped). simplified only works with query: qsub.php misparses the book name when simplified output is requested. Search aggregate modes (count_by_book, count_by_chapter, top_books, top_chapters) return per-book/per-chapter counts with total_count instead of verses, for ranking without fetching full text. Returns JSON.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"list_books":       map[string]any{"type": "boolean", "description": "List the 15 apocrypha books and return"},
					"book":             map[string]any{"type": "string", "description": apocryphaBookDescription()},
					"chapter":          map[string]any{"type": "integer", "description": "Chapter number (required with book)"},
					"verse":            map[string]any{"type": "string", "description": "Verse or range: '1' or '1-5' (omit for whole chapter)"},
					"query":            map[string]any{"type": "string", "description": "Keyword to search in apocrypha verses"},
					"from_book":        map[string]any{"type": "string", "description": "First book of the search range (must be used with to_book; same names as book)"},
					"to_book":          map[string]any{"type": "string", "description": "Last book of the search range (must be used with from_book; same names as book)"},
					"limit":            map[string]any{"type": "integer", "description": "Maximum search records to return (default 50; 0 = no limit parameter)"},
					"offset":           map[string]any{"type": "integer", "description": "Search records to skip (default 0)"},
					"index_only":       map[string]any{"type": "boolean", "description": "Return references without verse text (search only)"},
					"count_only":       map[string]any{"type": "boolean", "description": "Return only the total match count (search only)"},
					"count_by_book":    map[string]any{"type": "boolean", "description": "Aggregate: count matches per book instead of returning verses (ranking without fetching full text); mutually exclusive with count_only/limit/offset and other aggregate modes"},
					"count_by_chapter": map[string]any{"type": "boolean", "description": "Aggregate: count matches per chapter instead of returning verses"},
					"top_books":        map[string]any{"type": "integer", "description": "Aggregate: only the N books with the most matches"},
					"top_chapters":     map[string]any{"type": "integer", "description": "Aggregate: only the N chapters with the most matches"},
					"simplified":       map[string]any{"type": "boolean", "description": "Use simplified Chinese (search only)"},
					"version":          map[string]any{"type": "string", "description": "Apocrypha translation (default c1933; chdc HTML markup is stripped)", "enum": []string{"c1933", "chdc"}},
				},
			},
		},
		{
			Name:        "apostolic_fathers",
			Description: "Read or search Apostolic Fathers （使徒教父著作， 17 works incl. the seven letters of Ignatius as separate works) via FHL qaf.php/seaf.php. Pick exactly one mode: list_books=true (the 17 works), book with chapter (read; verse '1' or '1-5', omit for the whole chapter), or query (keyword search; results may include whole-work introductions with chap=0/sec=0). Translation is fixed （黃錫木主編）. Search aggregate modes (count_by_book, count_by_chapter, top_books, top_chapters) return per-work/per-chapter counts with total_count instead of verses, for ranking without fetching full text. Returns JSON.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"list_books":       map[string]any{"type": "boolean", "description": "List the 17 Apostolic Fathers works and return"},
					"book":             map[string]any{"type": "string", "description": apostolicFathersBookDescription()},
					"chapter":          map[string]any{"type": "integer", "description": "Chapter number (required with book)"},
					"verse":            map[string]any{"type": "string", "description": "Verse or range: '1' or '1-5' (omit for whole chapter)"},
					"query":            map[string]any{"type": "string", "description": "Keyword to search in Apostolic Fathers text"},
					"from_book":        map[string]any{"type": "string", "description": "First work of the search range (must be used with to_book; same names as book)"},
					"to_book":          map[string]any{"type": "string", "description": "Last work of the search range (must be used with from_book; same names as book)"},
					"limit":            map[string]any{"type": "integer", "description": "Maximum search records to return (default 50; 0 = no limit parameter)"},
					"offset":           map[string]any{"type": "integer", "description": "Search records to skip (default 0)"},
					"index_only":       map[string]any{"type": "boolean", "description": "Return references without text (search only)"},
					"count_only":       map[string]any{"type": "boolean", "description": "Return only the total match count (search only)"},
					"count_by_book":    map[string]any{"type": "boolean", "description": "Aggregate: count matches per book instead of returning verses (ranking without fetching full text); mutually exclusive with count_only/limit/offset and other aggregate modes"},
					"count_by_chapter": map[string]any{"type": "boolean", "description": "Aggregate: count matches per chapter instead of returning verses"},
					"top_books":        map[string]any{"type": "integer", "description": "Aggregate: only the N books with the most matches"},
					"top_chapters":     map[string]any{"type": "integer", "description": "Aggregate: only the N chapters with the most matches"},
					"simplified":       map[string]any{"type": "boolean", "description": "Use simplified Chinese"},
				},
			},
		},
		{
			Name:        "places",
			Description: "List places and objects mentioned in a verse via FHL sobj.php. Returns JSON with the full objpath coordinates (single lat,lon point, polyline for rivers/routes, empty for objects) and a detail_url deep link per record; when has_collect=1, photos and collected descriptions are on that detail page. Set detail to one record id or name from the result to fetch its detail page as markdown (truncated, source cited). Set sites_only=true to hide objects (is_site=0) and list only places. Omit verse for the whole chapter.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"book":       map[string]any{"type": []string{"string", "integer"}, "description": "Bible book: ID 1-66, Chinese abbreviation, English name, or FHL abbreviation (e.g. 8, 得, or Ruth; required)"},
					"chapter":    map[string]any{"type": "integer", "description": "Chapter number (required)"},
					"verse":      map[string]any{"type": "string", "description": "Verse expression: '2', '1-3', or '1,2' (omit for whole chapter)"},
					"sites_only": map[string]any{"type": "boolean", "description": "Only list places (is_site=1), hiding objects (default false)"},
					"detail":     map[string]any{"type": "string", "description": "Fetch one place detail page as markdown, selected by id or name from this result (e.g. \"2\" or \"伯利恆\")"},
				},
				"required": []string{"book", "chapter"},
			},
		},
		{
			Name:        "calendar",
			Description: "Hebrew calendar: 12 months (number, Chinese name/aliases e.g. 亞筆=尼散， English name, approximate Gregorian month, feasts, scripture refs) and 9 feasts （逾越節 Passover, 除酵節， 初熟節， 七七節， 吹角節， 贖罪日， 住棚節， 普珥節， 修殿節） with dates and scripture references. Static table curated from FHL MONTH topic T0003429. Approximate Gregorian months only (lunar drift); no exact date conversion and no event dating. Pick month, feast, or list=true. Returns JSON.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"month": map[string]any{"type": []string{"string", "integer"}, "description": "Month: 1-12, Chinese name/alias （亞筆/尼散/提斯利）, or English name (Abib/Nisan)"},
					"feast": map[string]any{"type": "string", "description": "Feast name, Chinese or English （逾越節/Passover)"},
					"list":  map[string]any{"type": "boolean", "description": "List all 12 months and 9 feasts"},
				},
			},
		},
		{
			Name:        "measure",
			Description: "Convert biblical weights, measures, and money using the FHL measurement tables (https://bible.fhl.net/new/measurement.html); offline, no upstream call. category is one of weight, length, liquid, solid, ot-money, nt-money. unit accepts the English slug (talent, denarius, cubit, kg) or the Chinese name （他連得、一錢銀子、肘、公斤）; set list=true to enumerate every category and unit instead of converting (cannot combine with category/unit/value). Returns JSON with the value expressed in every unit of the category plus source_refs. Example: category=nt-money, unit=denarius, value=200 gives mina=2 （二十兩銀子 = 二錠銀子）.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"category": map[string]any{"type": "string", "description": "Conversion table", "enum": fhl.MeasureCategoryNames()},
					"unit":     map[string]any{"type": "string", "description": "Unit slug or Chinese name, e.g. denarius or 一錢銀子 (see list=true)"},
					"value":    map[string]any{"type": "number", "description": "Value to convert (must be positive)"},
					"list":     map[string]any{"type": "boolean", "description": "List all categories and units and return; cannot combine with category/unit/value"},
				},
			},
		},
		{
			Name:        "versions",
			Description: "List Bible translation version codes with names and categories (中文譯本, 珍本, 英文, 原文, 台語, 客語, 原住民族語, 外語). Returns JSON. Use the codes as the version argument of verse/search.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"category": map[string]any{"type": "string", "description": "Only list versions in this category", "enum": fhl.VersionCategories()},
				},
			},
		},
	}
}

// call dispatches to the named tool and returns (content, isError).
func (ts *toolSet) call(ctx context.Context, name string, args json.RawMessage) ([]textContent, bool) {
	timeout := ts.deps.Timeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	switch name {
	case "verse":
		return ts.callVerse(reqCtx, args)
	case "books":
		return ts.callBooks()
	case "commentary":
		return ts.callCommentary(reqCtx, args)
	case "words":
		return ts.callWords(reqCtx, args)
	case "search":
		return ts.callSearch(reqCtx, args)
	case "dict":
		return ts.callDict(reqCtx, args)
	case "commentary_search":
		return ts.callCommentarySearch(reqCtx, args)
	case "topic":
		return ts.callTopic(reqCtx, args)
	case "apocrypha":
		return ts.callApocrypha(reqCtx, args)
	case "apostolic_fathers":
		return ts.callApostolicFathers(reqCtx, args)
	case "places":
		return ts.callPlaces(reqCtx, args)
	case "calendar":
		return ts.callCalendar(args)
	case "measure":
		return ts.callMeasure(args)
	case "versions":
		return ts.callVersions(args)
	default:
		return errorContent(fmt.Sprintf("unknown tool: %q", name)), true
	}
}

// --- verse ---

type verseArgs struct {
	Book       int    `json:"book"`
	Chapter    int    `json:"chapter"`
	Verse      string `json:"verse"`
	Ref        string `json:"ref"`
	Version    string `json:"version"`
	Simplified bool   `json:"simplified"`
	Strong     bool   `json:"strong"`
}

func (ts *toolSet) callVerse(ctx context.Context, raw json.RawMessage) ([]textContent, bool) {
	var a verseArgs
	if err := json.Unmarshal(orEmpty(raw), &a); err != nil {
		return errorContent("invalid arguments: " + err.Error()), true
	}
	if a.Version == "" {
		a.Version = "nstrunv"
	}
	if a.Ref != "" {
		if a.Book != 0 || a.Chapter != 0 || a.Verse != "" {
			return errorContent("ref cannot be combined with book, chapter, or verse"), true
		}
		if a.Strong {
			return errorContent("ref does not support strong"), true
		}
		if a.Simplified {
			return errorContent("ref does not support simplified (simplified Chinese not supported)"), true
		}
		return ts.callVerseRef(ctx, a)
	}
	query := fhl.QBQuery{
		Book:       a.Book,
		Chapter:    a.Chapter,
		Verse:      a.Verse,
		Version:    a.Version,
		Strong:     a.Strong,
		Simplified: a.Simplified,
	}
	if err := query.Validate(); err != nil {
		return errorContent(err.Error()), true
	}

	fetcher := ts.deps.Fetcher
	if fetcher == nil {
		fetcher = fhl.NewClient(nil)
	}
	resp, err := fetcher.Fetch(ctx, query)
	if err != nil {
		return errorContent(err.Error()), true
	}
	var buf bytes.Buffer
	if err := output.Render(&buf, output.FormatText, resp); err != nil {
		return errorContent("render: " + err.Error()), true
	}
	return []textContent{{Type: "text", Text: buf.String()}}, false
}

func (ts *toolSet) callVerseRef(ctx context.Context, a verseArgs) ([]textContent, bool) {
	query := fhl.QSBQuery{Ref: a.Ref, Version: a.Version}
	if err := query.Validate(); err != nil {
		return errorContent(err.Error()), true
	}
	fetcher := ts.deps.ReferenceFetcher
	if fetcher == nil {
		fetcher = fhl.NewReferenceClient(nil)
	}
	resp, err := fetcher.FetchReference(ctx, query)
	if err != nil {
		if errors.Is(err, fhl.ErrInvalidQSBResponse) {
			return errorContent("could not parse reference. " + output.RefNotFoundHint), true
		}
		return errorContent(err.Error()), true
	}
	var buf bytes.Buffer
	if err := output.RenderRef(&buf, output.FormatText, resp); err != nil {
		return errorContent("render: " + err.Error()), true
	}
	return []textContent{{Type: "text", Text: buf.String()}}, false
}

// --- books ---

func (ts *toolSet) callBooks() ([]textContent, bool) {
	var buf bytes.Buffer
	if err := output.RenderBooks(&buf, output.FormatText, fhl.AllBooks); err != nil {
		return errorContent("render: " + err.Error()), true
	}
	return []textContent{{Type: "text", Text: buf.String()}}, false
}

// --- commentary ---

type commentaryArgs struct {
	Book        int   `json:"book"`
	Chapter     int   `json:"chapter"`
	Verse       int   `json:"verse"`
	Sources     []int `json:"sources"`
	ListSources bool  `json:"list_sources"`
	Simplified  bool  `json:"simplified"`
}

func (ts *toolSet) callCommentary(ctx context.Context, raw json.RawMessage) ([]textContent, bool) {
	var a commentaryArgs
	if err := json.Unmarshal(orEmpty(raw), &a); err != nil {
		return errorContent("invalid arguments: " + err.Error()), true
	}
	if a.ListSources && (len(a.Sources) > 0 || a.Book != 0 || a.Chapter != 0 || a.Verse != 0) {
		return errorContent("list_sources cannot be combined with book, chapter, verse, or sources"), true
	}
	query := fhl.SCQuery{
		Book:       a.Book,
		Chapter:    a.Chapter,
		Verse:      a.Verse,
		Sources:    a.Sources,
		Simplified: a.Simplified,
	}
	if !a.ListSources {
		if err := query.Validate(); err != nil {
			return errorContent(err.Error()), true
		}
	}

	fetcher := ts.deps.CommentaryFetcher
	if fetcher == nil {
		fetcher = fhl.NewCommentaryClient(nil)
	}
	if a.ListSources {
		sourcesResp, err := fetcher.FetchCommentarySources(ctx, a.Simplified)
		if err != nil {
			return errorContent(err.Error()), true
		}
		var buf bytes.Buffer
		if err := output.RenderCommentarySources(&buf, output.FormatJSON, sourcesResp); err != nil {
			return errorContent("render: " + err.Error()), true
		}
		return []textContent{{Type: "text", Text: buf.String()}}, false
	}
	resp, err := fetcher.FetchCommentary(ctx, query)
	if err != nil {
		return errorContent(err.Error()), true
	}
	var buf bytes.Buffer
	if err := output.RenderCommentary(&buf, output.FormatText, resp); err != nil {
		return errorContent("render: " + err.Error()), true
	}
	return []textContent{{Type: "text", Text: buf.String()}}, false
}

// --- words ---

type wordsArgs struct {
	Book       int  `json:"book"`
	Chapter    int  `json:"chapter"`
	Verse      int  `json:"verse"`
	Simplified bool `json:"simplified"`
}

func (ts *toolSet) callWords(ctx context.Context, raw json.RawMessage) ([]textContent, bool) {
	var a wordsArgs
	if err := json.Unmarshal(orEmpty(raw), &a); err != nil {
		return errorContent("invalid arguments: " + err.Error()), true
	}
	query := fhl.QPQuery{
		Book:       a.Book,
		Chapter:    a.Chapter,
		Verse:      a.Verse,
		Simplified: a.Simplified,
	}
	if err := query.Validate(); err != nil {
		return errorContent(err.Error()), true
	}

	fetcher := ts.deps.WordAnalysisFetcher
	if fetcher == nil {
		fetcher = fhl.NewWordAnalysisClient(nil)
	}
	resp, err := fetcher.FetchWordAnalysis(ctx, query)
	if err != nil {
		return errorContent(err.Error()), true
	}
	var buf bytes.Buffer
	if err := output.RenderWordAnalysis(&buf, output.FormatText, resp); err != nil {
		return errorContent("render: " + err.Error()), true
	}
	return []textContent{{Type: "text", Text: buf.String()}}, false
}

// --- search ---

type searchArgs struct {
	Query          string `json:"query"`
	Orig           string `json:"orig"`
	Version        string `json:"version"`
	Range          string `json:"range"`
	FromBook       int    `json:"from_book"`
	ToBook         int    `json:"to_book"`
	Limit          *int   `json:"limit"`
	Offset         int    `json:"offset"`
	CountOnly      bool   `json:"count_only"`
	IndexOnly      bool   `json:"index_only"`
	Simplified     bool   `json:"simplified"`
	CountByBook    bool   `json:"count_by_book"`
	CountByChapter bool   `json:"count_by_chapter"`
	TopBooks       *int   `json:"top_books"`
	TopChapters    *int   `json:"top_chapters"`
}

// aggregateOptionsFromArgs converts the MCP aggregate arguments shared by
// search, apocrypha, and apostolic_fathers. Explicit limit/offset or a
// non-positive top N is an error, matching the CLI.
func aggregateOptionsFromArgs(countByBook, countByChapter bool, topBooks, topChapters, limit *int, offset int) (fhl.AggregateOptions, error) {
	options := fhl.AggregateOptions{CountByBook: countByBook, CountByChapter: countByChapter}
	if topBooks != nil {
		if *topBooks < 1 {
			return options, fmt.Errorf("top_books must be positive")
		}
		options.TopBooks = *topBooks
	}
	if topChapters != nil {
		if *topChapters < 1 {
			return options, fmt.Errorf("top_chapters must be positive")
		}
		options.TopChapters = *topChapters
	}
	if options.Mode() != fhl.AggregateNone {
		if limit != nil {
			return options, fmt.Errorf("aggregate modes cannot be combined with limit")
		}
		if offset != 0 {
			return options, fmt.Errorf("aggregate modes cannot be combined with offset")
		}
	}
	return options, nil
}

func (ts *toolSet) callSearch(ctx context.Context, raw json.RawMessage) ([]textContent, bool) {
	var a searchArgs
	if err := json.Unmarshal(orEmpty(raw), &a); err != nil {
		return errorContent("invalid arguments: " + err.Error()), true
	}
	if a.Version == "" {
		a.Version = "unv"
	}
	aggregateOptions, err := aggregateOptionsFromArgs(a.CountByBook, a.CountByChapter, a.TopBooks, a.TopChapters, a.Limit, a.Offset)
	if err != nil {
		return errorContent(err.Error()), true
	}
	limit := 100
	if a.Limit != nil {
		limit = *a.Limit
	} else if aggregateOptions.Mode() != fhl.AggregateNone {
		limit = 0
	}

	var origCode int
	switch a.Orig {
	case "", "keyword":
		origCode = fhl.SearchKeyword
	case "greek":
		origCode = fhl.SearchGreek
	case "hebrew":
		origCode = fhl.SearchHebrew
	default:
		return errorContent(fmt.Sprintf("unsupported orig %q (use keyword, greek, or hebrew)", a.Orig)), true
	}

	var rangeCode int
	switch a.Range {
	case "", "all":
		rangeCode = fhl.SearchRangeAll
	case "nt":
		rangeCode = fhl.SearchRangeNT
	case "ot":
		rangeCode = fhl.SearchRangeOT
	default:
		return errorContent(fmt.Sprintf("unsupported range %q (use all, nt, or ot)", a.Range)), true
	}
	if (a.FromBook == 0) != (a.ToBook == 0) {
		return errorContent("from_book and to_book must be used together"), true
	}
	if a.FromBook != 0 {
		if rangeCode != fhl.SearchRangeAll {
			return errorContent("range conflicts with from_book/to_book"), true
		}
		rangeCode = fhl.SearchRangeBooks
	}

	query := fhl.SEQuery{
		Version:    a.Version,
		Orig:       origCode,
		Query:      a.Query,
		Range:      rangeCode,
		RangeFrom:  a.FromBook,
		RangeTo:    a.ToBook,
		Limit:      limit,
		Offset:     a.Offset,
		Simplified: a.Simplified,
		CountOnly:  a.CountOnly,
		IndexOnly:  a.IndexOnly,
		Aggregate:  aggregateOptions,
	}
	if err := query.Validate(); err != nil {
		return errorContent(err.Error()), true
	}

	fetcher := ts.deps.SearchFetcher
	if fetcher == nil {
		fetcher = fhl.NewSearchClient(nil)
	}
	resp, err := fetcher.FetchSearch(ctx, query)
	if err != nil {
		return errorContent(err.Error()), true
	}
	var buf bytes.Buffer
	if err := output.RenderSearch(&buf, output.FormatJSON, query, resp); err != nil {
		return errorContent("render: " + err.Error()), true
	}
	return []textContent{{Type: "text", Text: buf.String()}}, false
}

// --- dict ---

// strongRef accepts a Strong's number as JSON string ("G26", "H26", "26")
// or bare JSON number (26) for backward compatibility.
type strongRef string

func (r *strongRef) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*r = strongRef(s)
		return nil
	}
	var n int
	if err := json.Unmarshal(data, &n); err != nil {
		return fmt.Errorf("sn must be a string like \"G26\"/\"H26\" or a positive number")
	}
	*r = strongRef(fmt.Sprintf("%d", n))
	return nil
}

type dictArgs struct {
	SN         strongRef `json:"sn"`
	Testament  string    `json:"testament"`
	Simplified bool      `json:"simplified"`
	Keyword    string    `json:"keyword"`
	Limit      *int      `json:"limit"`
	Top        *int      `json:"top"`
}

func (ts *toolSet) callDict(ctx context.Context, raw json.RawMessage) ([]textContent, bool) {
	var a dictArgs
	if err := json.Unmarshal(orEmpty(raw), &a); err != nil {
		return errorContent("invalid arguments: " + err.Error()), true
	}
	testament := fhl.DictNT
	switch a.Testament {
	case "", "nt":
	case "ot":
		testament = fhl.DictOT
	default:
		return errorContent(fmt.Sprintf("unsupported testament %q (use nt or ot)", a.Testament)), true
	}
	if a.Top != nil {
		if string(a.SN) != "" || a.Keyword != "" {
			return errorContent("top and sn/keyword are mutually exclusive"), true
		}
		if a.Simplified {
			return errorContent("simplified is not supported with top"), true
		}
		query := fhl.DictTopQuery{Testament: testament, Top: *a.Top}
		if err := query.Validate(); err != nil {
			return errorContent(err.Error()), true
		}
		fetcher := ts.deps.DictTopFetcher
		if fetcher == nil {
			fetcher = fhl.NewDictTopClient(nil)
		}
		resp, err := fetcher.FetchDictTop(ctx, query)
		if err != nil {
			return errorContent(err.Error()), true
		}
		var buf bytes.Buffer
		if err := output.RenderDictTop(&buf, output.FormatJSON, resp); err != nil {
			return errorContent("render: " + err.Error()), true
		}
		return []textContent{{Type: "text", Text: buf.String()}}, false
	}
	if a.Keyword != "" {
		if string(a.SN) != "" {
			return errorContent("keyword and sn are mutually exclusive"), true
		}
		if a.Simplified {
			return errorContent("simplified is not supported with keyword"), true
		}
		limit := 50
		if a.Limit != nil {
			limit = *a.Limit
		}
		if limit < 0 || limit > fhl.MaxLimit {
			return errorContent(fmt.Sprintf("limit must be between 0 and %d (0 = all)", fhl.MaxLimit)), true
		}
		query := fhl.DictKeywordQuery{Testament: testament, Keyword: a.Keyword}
		if err := query.Validate(); err != nil {
			return errorContent(err.Error()), true
		}
		fetcher := ts.deps.DictKeywordFetcher
		if fetcher == nil {
			fetcher = fhl.NewDictKeywordClient(nil)
		}
		resp, err := fetcher.FetchDictKeyword(ctx, query)
		if err != nil {
			return errorContent(err.Error()), true
		}
		var buf bytes.Buffer
		if err := output.RenderDictKeyword(&buf, output.FormatJSON, resp, limit); err != nil {
			return errorContent("render: " + err.Error()), true
		}
		return []textContent{{Type: "text", Text: buf.String()}}, false
	}
	if string(a.SN) == "" {
		return errorContent("one of sn, keyword, or top is required"), true
	}
	refTestament, snNumber, prefixed, err := fhl.ParseStrongRef(string(a.SN))
	if err != nil {
		return errorContent(err.Error()), true
	}
	if prefixed {
		if a.Testament != "" && testament != refTestament {
			return errorContent(fmt.Sprintf("sn %q conflicts with testament %q", string(a.SN), a.Testament)), true
		}
		testament = refTestament
	}
	query := fhl.SDQuery{
		Testament:  testament,
		SN:         snNumber,
		Simplified: a.Simplified,
	}
	if err := query.Validate(); err != nil {
		return errorContent(err.Error()), true
	}

	fetcher := ts.deps.DictFetcher
	if fetcher == nil {
		fetcher = fhl.NewDictClient(nil)
	}
	resp, err := fetcher.FetchDict(ctx, query)
	if err != nil {
		return errorContent(err.Error()), true
	}
	var buf bytes.Buffer
	if err := output.RenderDict(&buf, output.FormatJSON, resp); err != nil {
		return errorContent("render: " + err.Error()), true
	}
	return []textContent{{Type: "text", Text: buf.String()}}, false
}

// --- commentary_search ---

type commentarySearchArgs struct {
	Query      string `json:"query"`
	Sources    []int  `json:"sources"`
	Limit      *int   `json:"limit"`
	Offset     int    `json:"offset"`
	Simplified bool   `json:"simplified"`
}

func (ts *toolSet) callCommentarySearch(ctx context.Context, raw json.RawMessage) ([]textContent, bool) {
	var a commentarySearchArgs
	if err := json.Unmarshal(orEmpty(raw), &a); err != nil {
		return errorContent("invalid arguments: " + err.Error()), true
	}
	sources := a.Sources
	if len(sources) == 0 {
		sources = []int{fhl.DefaultCommentarySearchSource}
	}
	limit := 50
	if a.Limit != nil {
		limit = *a.Limit
	}
	if limit < 0 || limit > 500 {
		return errorContent("limit must be between 0 and 500 (0 = all matches)"), true
	}
	if a.Offset < 0 || a.Offset > fhl.MaxOffset {
		return errorContent(fmt.Sprintf("offset must be between 0 and %d", fhl.MaxOffset)), true
	}
	query := fhl.SSCQuery{
		Sources:    sources,
		Query:      a.Query,
		Simplified: a.Simplified,
	}
	if err := query.Validate(); err != nil {
		return errorContent(err.Error()), true
	}

	fetcher := ts.deps.CommentarySearchFetcher
	if fetcher == nil {
		fetcher = fhl.NewCommentarySearchClient(nil)
	}
	resp, err := fetcher.FetchCommentarySearch(ctx, query)
	if err != nil {
		return errorContent(err.Error()), true
	}
	page := output.NewCommentarySearchPage(resp, limit, a.Offset)
	var buf bytes.Buffer
	if err := output.RenderCommentarySearch(&buf, output.FormatJSON, page); err != nil {
		return errorContent("render: " + err.Error()), true
	}
	return []textContent{{Type: "text", Text: buf.String()}}, false
}

// --- topic ---

type topicArgs struct {
	Query      string `json:"query"`
	Book       string `json:"book"`
	ID         int    `json:"id"`
	List       bool   `json:"list"`
	Limit      *int   `json:"limit"`
	Offset     int    `json:"offset"`
	IndexOnly  bool   `json:"index_only"`
	CountOnly  bool   `json:"count_only"`
	Simplified bool   `json:"simplified"`
}

func (ts *toolSet) callTopic(ctx context.Context, raw json.RawMessage) ([]textContent, bool) {
	var a topicArgs
	if err := json.Unmarshal(orEmpty(raw), &a); err != nil {
		return errorContent("invalid arguments: " + err.Error()), true
	}
	bookName := a.Book
	if bookName == "" {
		bookName = "torrey-zh"
	}
	bookID, ok := fhl.ParseTopicBook(bookName)
	if !ok {
		return errorContent(fmt.Sprintf("unknown book %q (use torrey-en, naves-en, torrey-zh, naves-zh, or all)", a.Book)), true
	}
	limit := 10
	if a.List {
		limit = 0
	}
	if a.Limit != nil {
		limit = *a.Limit
	}
	if limit < 0 || limit > fhl.MaxLimit {
		return errorContent(fmt.Sprintf("limit must be between 0 and %d (0 = all matches; use offset to page)", fhl.MaxLimit)), true
	}
	if a.Offset < 0 || a.Offset > fhl.MaxOffset {
		return errorContent(fmt.Sprintf("offset must be between 0 and %d", fhl.MaxOffset)), true
	}
	query := fhl.STQuery{
		Book:       bookID,
		ID:         a.ID,
		Keyword:    a.Query,
		List:       a.List,
		CountOnly:  a.CountOnly,
		Simplified: a.Simplified,
	}
	if err := query.Validate(); err != nil {
		return errorContent(err.Error() + " (pick exactly one of query, id, list)"), true
	}
	fetcher := ts.deps.TopicFetcher
	if fetcher == nil {
		fetcher = fhl.NewTopicClient(nil)
	}
	resp, err := fetcher.FetchTopic(ctx, query)
	if err != nil {
		return errorContent(err.Error()), true
	}
	page := output.NewTopicPage(resp, query, limit, a.Offset, a.IndexOnly)
	var buf bytes.Buffer
	if err := output.RenderTopic(&buf, output.FormatJSON, page, a.IndexOnly, a.CountOnly); err != nil {
		return errorContent("render: " + err.Error()), true
	}
	return []textContent{{Type: "text", Text: buf.String()}}, false
}

// --- apocrypha ---

type apocryphaArgs struct {
	ListBooks      bool   `json:"list_books"`
	Book           string `json:"book"`
	Chapter        int    `json:"chapter"`
	Verse          string `json:"verse"`
	Query          string `json:"query"`
	FromBook       string `json:"from_book"`
	ToBook         string `json:"to_book"`
	Limit          *int   `json:"limit"`
	Offset         int    `json:"offset"`
	IndexOnly      bool   `json:"index_only"`
	CountOnly      bool   `json:"count_only"`
	Simplified     bool   `json:"simplified"`
	Version        string `json:"version"`
	CountByBook    bool   `json:"count_by_book"`
	CountByChapter bool   `json:"count_by_chapter"`
	TopBooks       *int   `json:"top_books"`
	TopChapters    *int   `json:"top_chapters"`
}

// apocryphaBookDescription lists the 15 apocrypha books with all three
// accepted names for the book parameter description.
func apocryphaBookDescription() string {
	desc := "Apocrypha book: Chinese abbreviation, full Chinese name, or English abbreviation. The 15 books (id 簡稱/全名/engs):\n"
	for _, b := range fhl.ApocryphaBooks {
		desc += fmt.Sprintf("  %d %s/%s/%s\n", b.ID, b.Chinese, b.Name, b.Engs)
	}
	return desc
}

func (ts *toolSet) callApocrypha(ctx context.Context, raw json.RawMessage) ([]textContent, bool) {
	var a apocryphaArgs
	if err := json.Unmarshal(orEmpty(raw), &a); err != nil {
		return errorContent("invalid arguments: " + err.Error()), true
	}
	if a.Version == "" {
		a.Version = fhl.ApocryphaVersionDefault
	}
	if a.Version != fhl.ApocryphaVersionDefault && a.Version != fhl.ApocryphaVersionCHDC {
		return errorContent(fmt.Sprintf("unsupported version %q (use c1933 or chdc)", a.Version)), true
	}
	modes := 0
	for _, on := range []bool{a.ListBooks, a.Book != "", a.Query != ""} {
		if on {
			modes++
		}
	}
	if modes != 1 {
		return errorContent("pick exactly one mode: list_books, book (read), or query (search)"), true
	}
	// Reject arguments that belong to another mode instead of silently
	// ignoring them.
	readSet := a.Chapter != 0 || a.Verse != ""
	searchSet := a.FromBook != "" || a.ToBook != "" || a.Limit != nil || a.Offset != 0 ||
		a.IndexOnly || a.CountOnly || a.Simplified ||
		a.CountByBook || a.CountByChapter || a.TopBooks != nil || a.TopChapters != nil
	switch {
	case a.ListBooks:
		if readSet || searchSet {
			return errorContent("list_books cannot be combined with read or search arguments"), true
		}
		var buf bytes.Buffer
		if err := output.RenderApocryphaBooks(&buf, output.FormatJSON, fhl.ApocryphaBooks); err != nil {
			return errorContent("render: " + err.Error()), true
		}
		return []textContent{{Type: "text", Text: buf.String()}}, false
	case a.Book != "":
		if a.Simplified {
			return errorContent("simplified is not supported when reading (book): qsub.php misparses the book name with simplified output; use it with query instead"), true
		}
		if searchSet {
			return errorContent("search arguments (from_book/to_book/limit/offset/index_only/count_only) cannot be combined with book"), true
		}
	default: // search
		if readSet {
			return errorContent("chapter/verse cannot be combined with query"), true
		}
	}

	fetcher := ts.deps.ApocryphaFetcher
	if fetcher == nil {
		fetcher = fhl.NewApocryphaClient(nil)
	}

	if a.Book != "" {
		book, ok := fhl.ParseApocryphaBook(a.Book)
		if !ok {
			return errorContent(fmt.Sprintf("unknown apocrypha book %q (use list_books to see valid names)", a.Book)), true
		}
		query := fhl.QSubQuery{
			BookID:  book.ID,
			Chapter: a.Chapter,
			Verse:   a.Verse,
			Version: a.Version,
		}
		if err := query.Validate(); err != nil {
			return errorContent(err.Error()), true
		}
		resp, err := fetcher.FetchApocrypha(ctx, query)
		if err != nil {
			return errorContent(err.Error()), true
		}
		var buf bytes.Buffer
		if err := output.RenderApocrypha(&buf, output.FormatJSON, resp); err != nil {
			return errorContent("render: " + err.Error()), true
		}
		return []textContent{{Type: "text", Text: buf.String()}}, false
	}

	if (a.FromBook == "") != (a.ToBook == "") {
		return errorContent("from_book and to_book must be used together"), true
	}
	aggregateOptions, err := aggregateOptionsFromArgs(a.CountByBook, a.CountByChapter, a.TopBooks, a.TopChapters, a.Limit, a.Offset)
	if err != nil {
		return errorContent(err.Error()), true
	}
	limit := 50
	if a.Limit != nil {
		limit = *a.Limit
	} else if a.CountOnly || aggregateOptions.Mode() != fhl.AggregateNone {
		// sesub.php caps record_count at limit even with count_only;
		// without an explicit limit, report the total.
		limit = 0
	}
	query := fhl.SESubQuery{
		Version:    a.Version,
		Query:      a.Query,
		Limit:      limit,
		Offset:     a.Offset,
		CountOnly:  a.CountOnly,
		IndexOnly:  a.IndexOnly,
		Simplified: a.Simplified,
		Aggregate:  aggregateOptions,
	}
	if a.FromBook != "" {
		from, ok := fhl.ParseApocryphaBook(a.FromBook)
		if !ok {
			return errorContent(fmt.Sprintf("unknown apocrypha book %q for from_book (use list_books to see valid names)", a.FromBook)), true
		}
		to, ok := fhl.ParseApocryphaBook(a.ToBook)
		if !ok {
			return errorContent(fmt.Sprintf("unknown apocrypha book %q for to_book (use list_books to see valid names)", a.ToBook)), true
		}
		query.RangeFrom = from.ID
		query.RangeTo = to.ID
	}
	if err := query.Validate(); err != nil {
		return errorContent(err.Error()), true
	}
	resp, err := fetcher.FetchApocryphaSearch(ctx, query)
	if err != nil {
		return errorContent(err.Error()), true
	}
	var buf bytes.Buffer
	if err := output.RenderApocryphaSearch(&buf, output.FormatJSON, query, resp); err != nil {
		return errorContent("render: " + err.Error()), true
	}
	return []textContent{{Type: "text", Text: buf.String()}}, false
}

// --- apostolic_fathers ---

type apostolicFathersArgs struct {
	ListBooks      bool   `json:"list_books"`
	Book           string `json:"book"`
	Chapter        int    `json:"chapter"`
	Verse          string `json:"verse"`
	Query          string `json:"query"`
	FromBook       string `json:"from_book"`
	ToBook         string `json:"to_book"`
	Limit          *int   `json:"limit"`
	Offset         int    `json:"offset"`
	IndexOnly      bool   `json:"index_only"`
	CountOnly      bool   `json:"count_only"`
	Simplified     bool   `json:"simplified"`
	CountByBook    bool   `json:"count_by_book"`
	CountByChapter bool   `json:"count_by_chapter"`
	TopBooks       *int   `json:"top_books"`
	TopChapters    *int   `json:"top_chapters"`
}

func apostolicFathersBookDescription() string {
	desc := "Apostolic Fathers work: full Chinese name or English abbreviation. The 17 works (id 全名/engs):\n"
	for _, b := range fhl.ApostolicFathersBooks {
		desc += fmt.Sprintf("  %d %s/%s\n", b.ID, b.Name, b.Engs)
	}
	return desc
}

func (ts *toolSet) callApostolicFathers(ctx context.Context, raw json.RawMessage) ([]textContent, bool) {
	var a apostolicFathersArgs
	if err := json.Unmarshal(orEmpty(raw), &a); err != nil {
		return errorContent("invalid arguments: " + err.Error()), true
	}
	modes := 0
	for _, on := range []bool{a.ListBooks, a.Book != "", a.Query != ""} {
		if on {
			modes++
		}
	}
	if modes != 1 {
		return errorContent("pick exactly one mode: list_books, book (read), or query (search)"), true
	}
	readSet := a.Chapter != 0 || a.Verse != ""
	searchSet := a.FromBook != "" || a.ToBook != "" || a.Limit != nil || a.Offset != 0 ||
		a.IndexOnly || a.CountOnly ||
		a.CountByBook || a.CountByChapter || a.TopBooks != nil || a.TopChapters != nil
	switch {
	case a.ListBooks:
		if readSet || searchSet || a.Simplified {
			return errorContent("list_books cannot be combined with read or search arguments"), true
		}
		var buf bytes.Buffer
		if err := output.RenderApostolicFathersBooks(&buf, output.FormatJSON, fhl.ApostolicFathersBooks); err != nil {
			return errorContent("render: " + err.Error()), true
		}
		return []textContent{{Type: "text", Text: buf.String()}}, false
	case a.Book != "":
		if searchSet {
			return errorContent("search arguments (from_book/to_book/limit/offset/index_only/count_only) cannot be combined with book"), true
		}
	default:
		if readSet {
			return errorContent("chapter/verse cannot be combined with query"), true
		}
	}

	fetcher := ts.deps.ApostolicFathersFetcher
	if fetcher == nil {
		fetcher = fhl.NewApostolicFathersClient(nil)
	}

	if a.Book != "" {
		book, ok := fhl.ParseApostolicFathersBook(a.Book)
		if !ok {
			return errorContent(fmt.Sprintf("unknown apostolic-fathers book %q (use list_books to see valid names)", a.Book)), true
		}
		query := fhl.QAFQuery{
			BookID:     book.ID,
			Chapter:    a.Chapter,
			Verse:      a.Verse,
			Simplified: a.Simplified,
		}
		if err := query.Validate(); err != nil {
			return errorContent(err.Error()), true
		}
		resp, err := fetcher.FetchApostolicFathers(ctx, query)
		if err != nil {
			return errorContent(err.Error()), true
		}
		var buf bytes.Buffer
		if err := output.RenderApostolicFathers(&buf, output.FormatJSON, resp); err != nil {
			return errorContent("render: " + err.Error()), true
		}
		return []textContent{{Type: "text", Text: buf.String()}}, false
	}

	if (a.FromBook == "") != (a.ToBook == "") {
		return errorContent("from_book and to_book must be used together"), true
	}
	aggregateOptions, err := aggregateOptionsFromArgs(a.CountByBook, a.CountByChapter, a.TopBooks, a.TopChapters, a.Limit, a.Offset)
	if err != nil {
		return errorContent(err.Error()), true
	}
	limit := 50
	if a.Limit != nil {
		limit = *a.Limit
	} else if a.CountOnly || aggregateOptions.Mode() != fhl.AggregateNone {
		limit = 0
	}
	query := fhl.SEAFQuery{
		Query:      a.Query,
		Limit:      limit,
		Offset:     a.Offset,
		CountOnly:  a.CountOnly,
		IndexOnly:  a.IndexOnly,
		Simplified: a.Simplified,
		Aggregate:  aggregateOptions,
	}
	if a.FromBook != "" {
		from, ok := fhl.ParseApostolicFathersBook(a.FromBook)
		if !ok {
			return errorContent(fmt.Sprintf("unknown apostolic-fathers book %q for from_book (use list_books to see valid names)", a.FromBook)), true
		}
		to, ok := fhl.ParseApostolicFathersBook(a.ToBook)
		if !ok {
			return errorContent(fmt.Sprintf("unknown apostolic-fathers book %q for to_book (use list_books to see valid names)", a.ToBook)), true
		}
		query.RangeFrom = from.ID
		query.RangeTo = to.ID
	}
	if err := query.Validate(); err != nil {
		return errorContent(err.Error()), true
	}
	resp, err := fetcher.FetchApostolicFathersSearch(ctx, query)
	if err != nil {
		return errorContent(err.Error()), true
	}
	var buf bytes.Buffer
	if err := output.RenderApostolicFathersSearch(&buf, output.FormatJSON, query, resp); err != nil {
		return errorContent("render: " + err.Error()), true
	}
	return []textContent{{Type: "text", Text: buf.String()}}, false
}

// --- places ---

// bookRef accepts a canonical book as JSON string ("8", "得", "Ruth") or
// bare JSON number (8).
type bookRef string

func (r *bookRef) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*r = bookRef(s)
		return nil
	}
	var n int
	if err := json.Unmarshal(data, &n); err != nil {
		return fmt.Errorf("book must be a book ID 1-66 or a book name like \"得\"/\"Ruth\"")
	}
	*r = bookRef(fmt.Sprintf("%d", n))
	return nil
}

type placesArgs struct {
	Book      bookRef `json:"book"`
	Chapter   int     `json:"chapter"`
	Verse     string  `json:"verse"`
	SitesOnly bool    `json:"sites_only"`
	Detail    string  `json:"detail"`
}

func (ts *toolSet) callPlaces(ctx context.Context, raw json.RawMessage) ([]textContent, bool) {
	var a placesArgs
	if err := json.Unmarshal(orEmpty(raw), &a); err != nil {
		return errorContent("invalid arguments: " + err.Error()), true
	}
	book, ok := fhl.ParseBook(string(a.Book))
	if !ok {
		return errorContent(fmt.Sprintf("unknown book %q (use an ID 1-66, Chinese abbreviation, English name, or FHL abbreviation)", string(a.Book))), true
	}
	query := fhl.SObjQuery{
		Book:    book.ID,
		Chapter: a.Chapter,
		Verse:   a.Verse,
	}
	if err := query.Validate(); err != nil {
		return errorContent(err.Error()), true
	}
	fetcher := ts.deps.PlacesFetcher
	if fetcher == nil {
		fetcher = fhl.NewPlacesClient(nil)
	}
	resp, err := fetcher.FetchPlaces(ctx, query)
	if err != nil {
		return errorContent(err.Error()), true
	}
	if a.Detail != "" {
		rec, err := fhl.MatchPlaceDetail(resp.Records, a.Detail)
		if err != nil {
			return errorContent(err.Error()), true
		}
		df, ok := fetcher.(fhl.PlaceDetailFetcher)
		if !ok {
			df = fhl.NewPlacesClient(nil)
		}
		d, err := df.FetchPlaceDetail(ctx, int(rec.ID))
		if err != nil {
			return errorContent(err.Error()), true
		}
		var buf bytes.Buffer
		if err := output.RenderPlaceDetail(&buf, output.FormatJSON, d); err != nil {
			return errorContent("render: " + err.Error()), true
		}
		return []textContent{{Type: "text", Text: buf.String()}}, false
	}
	var buf bytes.Buffer
	if err := output.RenderPlaces(&buf, output.FormatJSON, resp, a.SitesOnly); err != nil {
		return errorContent("render: " + err.Error()), true
	}
	return []textContent{{Type: "text", Text: buf.String()}}, false
}

// --- measure ---

type measureArgs struct {
	Category string  `json:"category"`
	Unit     string  `json:"unit"`
	Value    float64 `json:"value"`
	List     bool    `json:"list"`
}

type calendarArgs struct {
	Month json.RawMessage `json:"month"`
	Feast string          `json:"feast"`
	List  bool            `json:"list"`
}

func (ts *toolSet) callCalendar(raw json.RawMessage) ([]textContent, bool) {
	var a calendarArgs
	if err := json.Unmarshal(orEmpty(raw), &a); err != nil {
		return errorContent("invalid arguments: " + err.Error()), true
	}
	monthQuery := ""
	if len(a.Month) > 0 && string(a.Month) != "null" {
		var s string
		if err := json.Unmarshal(a.Month, &s); err == nil {
			monthQuery = s
		} else {
			var n int
			if err := json.Unmarshal(a.Month, &n); err != nil {
				return errorContent("month must be a string or integer"), true
			}
			monthQuery = fmt.Sprint(n)
		}
	}
	modes := 0
	for _, on := range []bool{monthQuery != "", a.Feast != "", a.List} {
		if on {
			modes++
		}
	}
	if modes != 1 {
		return errorContent("pick exactly one of month, feast, or list=true"), true
	}
	var months []fhl.CalendarMonth
	var feasts []fhl.CalendarFeast
	switch {
	case a.List:
		months, feasts = fhl.CalendarMonths, fhl.CalendarFeasts
	case monthQuery != "":
		m, err := fhl.LookupMonth(monthQuery)
		if err != nil {
			return errorContent(err.Error()), true
		}
		months = []fhl.CalendarMonth{m}
	default:
		f, err := fhl.LookupFeast(a.Feast)
		if err != nil {
			return errorContent(err.Error()), true
		}
		feasts = []fhl.CalendarFeast{f}
	}
	var buf bytes.Buffer
	if err := output.RenderCalendar(&buf, output.FormatJSON, months, feasts); err != nil {
		return errorContent("render: " + err.Error()), true
	}
	return []textContent{{Type: "text", Text: buf.String()}}, false
}

func (ts *toolSet) callMeasure(raw json.RawMessage) ([]textContent, bool) {
	var a measureArgs
	if err := json.Unmarshal(orEmpty(raw), &a); err != nil {
		return errorContent("invalid arguments: " + err.Error()), true
	}
	var buf bytes.Buffer
	if a.List {
		if a.Category != "" || a.Unit != "" || a.Value != 0 {
			return errorContent("list cannot be combined with category, unit, or value"), true
		}
		if err := output.RenderMeasureList(&buf, output.FormatJSON, fhl.MeasureCategories()); err != nil {
			return errorContent("render: " + err.Error()), true
		}
		return []textContent{{Type: "text", Text: buf.String()}}, false
	}
	if a.Category == "" || a.Unit == "" {
		return errorContent("category and unit are required (or set list=true)"), true
	}
	result, err := fhl.ConvertMeasure(a.Category, a.Unit, a.Value)
	if err != nil {
		return errorContent(err.Error()), true
	}
	if err := output.RenderMeasure(&buf, output.FormatJSON, result); err != nil {
		return errorContent("render: " + err.Error()), true
	}
	return []textContent{{Type: "text", Text: buf.String()}}, false
}

// --- versions ---

type versionsArgs struct {
	Category string `json:"category"`
}

func (ts *toolSet) callVersions(raw json.RawMessage) ([]textContent, bool) {
	var a versionsArgs
	if err := json.Unmarshal(orEmpty(raw), &a); err != nil {
		return errorContent("invalid arguments: " + err.Error()), true
	}
	versions, ok := fhl.FilterVersions(a.Category)
	if !ok {
		return errorContent(fmt.Sprintf("unknown category %q", a.Category)), true
	}
	var buf bytes.Buffer
	if err := output.RenderVersions(&buf, output.FormatJSON, versions); err != nil {
		return errorContent("render: " + err.Error()), true
	}
	return []textContent{{Type: "text", Text: buf.String()}}, false
}

// --- helpers ---

func errorContent(msg string) []textContent {
	return []textContent{{Type: "text", Text: msg}}
}

// orEmpty returns raw if non-nil, otherwise "{}" so Unmarshal into a struct works.
func orEmpty(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(`{}`)
	}
	return raw
}

// versionSchema builds a JSON Schema property for the verse --version parameter.
// It includes an enum of known codes and a description listing each code and name.
func versionSchema() map[string]any {
	codes := make([]string, 0, len(fhl.KnownVersions)+1)
	lines := make([]string, 0, len(fhl.KnownVersions)+1)
	codes = append(codes, "nstrunv")
	lines = append(lines, "nstrunv — 新標準譯本 (default)")
	for _, v := range fhl.KnownVersions {
		codes = append(codes, v.Code)
		lines = append(lines, fmt.Sprintf("%s — %s", v.Code, v.Name))
	}
	desc := "Translation version code (default: nstrunv).\nAvailable versions:\n"
	for _, l := range lines {
		desc += "  " + l + "\n"
	}
	return map[string]any{
		"type":        "string",
		"description": desc,
		"enum":        codes,
	}
}
