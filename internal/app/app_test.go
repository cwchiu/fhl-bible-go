package app

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

type fakeFetcher struct {
	response fhl.QBResponse
	err      error
}

func (f *fakeFetcher) Fetch(_ context.Context, _ fhl.QBQuery) (fhl.QBResponse, error) {
	return f.response, f.err
}

func successDeps() Dependencies {
	return Dependencies{
		Fetcher: &fakeFetcher{
			response: fhl.QBResponse{
				Status:      "success",
				RecordCount: 1,
				Version:     "nstrunv",
				Records: []fhl.Verse{{
					Book: 1, English: "Gen", Chinese: "\u5275",
					Chapter: 1, Verse: 1, BibleText: "\u8d77\u521d\uff0c\u795e\u5275\u9020\u5929\u5730\u3002",
				}},
			},
		},
	}
}

func TestRun_NoArgs(t *testing.T) {
	code := Run(context.Background(), nil, &bytes.Buffer{}, &bytes.Buffer{}, Dependencies{})
	if code != usageExitCode {
		t.Errorf("want exit %d for no args, got %d", usageExitCode, code)
	}
}

func TestRun_Help(t *testing.T) {
	var stdout bytes.Buffer
	code := Run(context.Background(), []string{"help"}, &stdout, &bytes.Buffer{}, Dependencies{})
	if code != 0 {
		t.Errorf("want exit 0 for help, got %d", code)
	}
	if !strings.Contains(stdout.String(), "verse") {
		t.Errorf("want usage mentioning verse, got: %q", stdout.String())
	}
}

func TestRun_UnknownCommand(t *testing.T) {
	code := Run(context.Background(), []string{"unknown"}, &bytes.Buffer{}, &bytes.Buffer{}, Dependencies{})
	if code != usageExitCode {
		t.Errorf("want exit %d for unknown command, got %d", usageExitCode, code)
	}
}

func TestRun_VerseSuccess_Text(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"verse", "--book", "1", "--chapter", "1", "--verse", "1"},
		&stdout, &stderr, successDeps(),
	)
	if code != 0 {
		t.Errorf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "起初") {
		t.Errorf("want verse text in stdout, got: %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Errorf("want empty stderr for text mode, got: %q", stderr.String())
	}
}

func TestRun_VerseSuccess_JSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"verse", "--book", "1", "--chapter", "1", "--output", "json"},
		&stdout, &stderr, successDeps(),
	)
	if code != 0 {
		t.Errorf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Errorf("want empty stderr for json mode, got: %q", stderr.String())
	}
	if !strings.HasPrefix(strings.TrimSpace(stdout.String()), "{") {
		t.Errorf("want JSON object in stdout, got: %q", stdout.String())
	}
}

func TestRun_VerseInvalidBook(t *testing.T) {
	code := Run(context.Background(),
		[]string{"verse", "--book", "0", "--chapter", "1"},
		&bytes.Buffer{}, &bytes.Buffer{}, Dependencies{},
	)
	if code != usageExitCode {
		t.Errorf("want exit %d for invalid book, got %d", usageExitCode, code)
	}
}

func TestRun_VerseInvalidChapter(t *testing.T) {
	code := Run(context.Background(),
		[]string{"verse", "--book", "1", "--chapter", "0"},
		&bytes.Buffer{}, &bytes.Buffer{}, Dependencies{},
	)
	if code != usageExitCode {
		t.Errorf("want exit %d for invalid chapter, got %d", usageExitCode, code)
	}
}

func TestRun_VersePositionalArgs(t *testing.T) {
	code := Run(context.Background(),
		[]string{"verse", "--book", "1", "--chapter", "1", "extra"},
		&bytes.Buffer{}, &bytes.Buffer{}, successDeps(),
	)
	if code != usageExitCode {
		t.Errorf("want exit %d for positional args, got %d", usageExitCode, code)
	}
}

func TestRun_VerseBadOutputFormat(t *testing.T) {
	code := Run(context.Background(),
		[]string{"verse", "--book", "1", "--chapter", "1", "--output", "xml"},
		&bytes.Buffer{}, &bytes.Buffer{}, Dependencies{},
	)
	if code != usageExitCode {
		t.Errorf("want exit %d for bad format, got %d", usageExitCode, code)
	}
}

func TestRun_VerseFetchError(t *testing.T) {
	deps := Dependencies{Fetcher: &fakeFetcher{err: errors.New("network error")}}
	code := Run(context.Background(),
		[]string{"verse", "--book", "1", "--chapter", "1"},
		&bytes.Buffer{}, &bytes.Buffer{}, deps,
	)
	if code != 1 {
		t.Errorf("want exit 1 for fetch error, got %d", code)
	}
}

func TestRun_VerseHelp(t *testing.T) {
	var stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"verse", "--help"},
		&bytes.Buffer{}, &stderr, Dependencies{},
	)
	if code != 0 {
		t.Errorf("want exit 0 for verse --help, got %d", code)
	}
	help := stderr.String()
	if !strings.Contains(help, "Available --version codes:") {
		t.Errorf("want version codes section in help, got:\n%s", help)
	}
	if !strings.Contains(help, "unv") || !strings.Contains(help, "和合本") {
		t.Errorf("want unv/和合本 in help version list, got:\n%s", help)
	}
	if !strings.Contains(help, "kjv") || !strings.Contains(help, "欽定本") {
		t.Errorf("want kjv/欽定本 in help version list, got:\n%s", help)
	}
}

func TestRun_BooksSuccess_Text(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"books"}, &stdout, &stderr, Dependencies{})
	if code != 0 {
		t.Errorf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "Gen") || !strings.Contains(out, "Rev") {
		t.Errorf("want Gen and Rev in output, got: %q", out[:min(len(out), 100)])
	}
	if stderr.Len() != 0 {
		t.Errorf("want empty stderr for books text, got: %q", stderr.String())
	}
}

func TestRun_BooksSuccess_JSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"books", "--output", "json"}, &stdout, &stderr, Dependencies{})
	if code != 0 {
		t.Errorf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if !strings.HasPrefix(strings.TrimSpace(stdout.String()), "[") {
		t.Errorf("want JSON array in stdout, got: %q", stdout.String()[:min(len(stdout.String()), 50)])
	}
	if stderr.Len() != 0 {
		t.Errorf("want empty stderr for books json, got: %q", stderr.String())
	}
}

func TestRun_BooksHelp(t *testing.T) {
	code := Run(context.Background(), []string{"books", "--help"}, &bytes.Buffer{}, &bytes.Buffer{}, Dependencies{})
	if code != 0 {
		t.Errorf("want exit 0 for books --help, got %d", code)
	}
}

func TestRun_BooksBadFormat(t *testing.T) {
	code := Run(context.Background(), []string{"books", "--output", "csv"}, &bytes.Buffer{}, &bytes.Buffer{}, Dependencies{})
	if code != usageExitCode {
		t.Errorf("want exit %d for bad format, got %d", usageExitCode, code)
	}
}

func TestRun_BooksPositionalArgs(t *testing.T) {
	code := Run(context.Background(), []string{"books", "extra"}, &bytes.Buffer{}, &bytes.Buffer{}, Dependencies{})
	if code != usageExitCode {
		t.Errorf("want exit %d for positional args, got %d", usageExitCode, code)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// --- commentary tests ---

type fakeCommentaryFetcher struct {
	response        fhl.SCResponse
	sourcesResponse fhl.SCValidBookResponse
	err             error
	last            fhl.SCQuery
}

func (f *fakeCommentaryFetcher) FetchCommentary(_ context.Context, q fhl.SCQuery) (fhl.SCResponse, error) {
	f.last = q
	return f.response, f.err
}

func (f *fakeCommentaryFetcher) FetchCommentarySources(_ context.Context, _ bool) (fhl.SCValidBookResponse, error) {
	return f.sourcesResponse, f.err
}

func commentaryDeps() Dependencies {
	return Dependencies{
		CommentaryFetcher: &fakeCommentaryFetcher{
			response: fhl.SCResponse{
				Status:      "success",
				RecordCount: 1,
				Records: []fhl.CommentaryRec{{
					Title:    "Commentary Note",
					BookName: "創世記",
					ComText:  "In the beginning God created...",
				}},
			},
		},
	}
}

func TestRun_CommentarySuccess_Text(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"commentary", "--book", "1", "--chapter", "1", "--verse", "10"},
		&stdout, &stderr, commentaryDeps(),
	)
	if code != 0 {
		t.Errorf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Commentary Note") {
		t.Errorf("want commentary title in stdout, got: %q", stdout.String())
	}
}

func TestRun_CommentarySuccess_JSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"commentary", "--book", "1", "--chapter", "1", "--output", "json"},
		&stdout, &stderr, commentaryDeps(),
	)
	if code != 0 {
		t.Errorf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if !strings.HasPrefix(strings.TrimSpace(stdout.String()), "{") {
		t.Errorf("want JSON object in stdout, got: %q", stdout.String())
	}
}

func TestRun_CommentaryInvalidBook(t *testing.T) {
	code := Run(context.Background(),
		[]string{"commentary", "--book", "0", "--chapter", "1"},
		&bytes.Buffer{}, &bytes.Buffer{}, Dependencies{},
	)
	if code != usageExitCode {
		t.Errorf("want exit %d for invalid book, got %d", usageExitCode, code)
	}
}

func TestRun_CommentaryInvalidChapter(t *testing.T) {
	code := Run(context.Background(),
		[]string{"commentary", "--book", "1", "--chapter", "0"},
		&bytes.Buffer{}, &bytes.Buffer{}, Dependencies{},
	)
	if code != usageExitCode {
		t.Errorf("want exit %d for invalid chapter, got %d", usageExitCode, code)
	}
}

func TestRun_CommentaryPositionalArgs(t *testing.T) {
	code := Run(context.Background(),
		[]string{"commentary", "--book", "1", "--chapter", "1", "extra"},
		&bytes.Buffer{}, &bytes.Buffer{}, commentaryDeps(),
	)
	if code != usageExitCode {
		t.Errorf("want exit %d for positional args, got %d", usageExitCode, code)
	}
}

func TestRun_CommentaryBadOutputFormat(t *testing.T) {
	code := Run(context.Background(),
		[]string{"commentary", "--book", "1", "--chapter", "1", "--output", "xml"},
		&bytes.Buffer{}, &bytes.Buffer{}, Dependencies{},
	)
	if code != usageExitCode {
		t.Errorf("want exit %d for bad format, got %d", usageExitCode, code)
	}
}

func TestRun_CommentaryFetchError(t *testing.T) {
	deps := Dependencies{CommentaryFetcher: &fakeCommentaryFetcher{err: errors.New("network error")}}
	code := Run(context.Background(),
		[]string{"commentary", "--book", "1", "--chapter", "1"},
		&bytes.Buffer{}, &bytes.Buffer{}, deps,
	)
	if code != 1 {
		t.Errorf("want exit 1 for fetch error, got %d", code)
	}
}

func TestRun_CommentaryHelp(t *testing.T) {
	code := Run(context.Background(),
		[]string{"commentary", "--help"},
		&bytes.Buffer{}, &bytes.Buffer{}, Dependencies{},
	)
	if code != 0 {
		t.Errorf("want exit 0 for commentary --help, got %d", code)
	}
}

// --- words tests ---

type fakeWordAnalysisFetcher struct {
	response fhl.QPResponse
	err      error
}

func (f *fakeWordAnalysisFetcher) FetchWordAnalysis(_ context.Context, _ fhl.QPQuery) (fhl.QPResponse, error) {
	return f.response, f.err
}

func wordsDeps() Dependencies {
	return Dependencies{
		WordAnalysisFetcher: &fakeWordAnalysisFetcher{
			response: fhl.QPResponse{
				Status:      "success",
				RecordCount: 2,
				N:           1,
				Records: []fhl.WordRec{
					{WordIndex: 0, Word: "וַיִּקְרָא", Explain: "直譯文字", ChineseF: "創世記", Chapter: 1, Verse: 10},
					{WordIndex: 1, Word: "word1", StrongNum: "07121", Explain: "喊叫"},
				},
			},
		},
	}
}

func TestRun_WordsSuccess_Text(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"words", "--book", "1", "--chapter", "1", "--verse", "10"},
		&stdout, &stderr, wordsDeps(),
	)
	if code != 0 {
		t.Errorf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "07121") {
		t.Errorf("want Strong's number in output, got: %q", stdout.String())
	}
}

func TestRun_WordsSuccess_JSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"words", "--book", "1", "--chapter", "1", "--verse", "1", "--output", "json"},
		&stdout, &stderr, wordsDeps(),
	)
	if code != 0 {
		t.Errorf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if !strings.HasPrefix(strings.TrimSpace(stdout.String()), "{") {
		t.Errorf("want JSON object in stdout, got: %q", stdout.String())
	}
}

func TestRun_WordsInvalidBook(t *testing.T) {
	code := Run(context.Background(),
		[]string{"words", "--book", "0", "--chapter", "1", "--verse", "1"},
		&bytes.Buffer{}, &bytes.Buffer{}, Dependencies{},
	)
	if code != usageExitCode {
		t.Errorf("want exit %d for invalid book, got %d", usageExitCode, code)
	}
}

func TestRun_WordsInvalidChapter(t *testing.T) {
	code := Run(context.Background(),
		[]string{"words", "--book", "1", "--chapter", "0", "--verse", "1"},
		&bytes.Buffer{}, &bytes.Buffer{}, Dependencies{},
	)
	if code != usageExitCode {
		t.Errorf("want exit %d for invalid chapter, got %d", usageExitCode, code)
	}
}

func TestRun_WordsInvalidVerse(t *testing.T) {
	code := Run(context.Background(),
		[]string{"words", "--book", "1", "--chapter", "1", "--verse", "0"},
		&bytes.Buffer{}, &bytes.Buffer{}, Dependencies{},
	)
	if code != usageExitCode {
		t.Errorf("want exit %d for verse=0, got %d", usageExitCode, code)
	}
}

func TestRun_WordsPositionalArgs(t *testing.T) {
	code := Run(context.Background(),
		[]string{"words", "--book", "1", "--chapter", "1", "--verse", "1", "extra"},
		&bytes.Buffer{}, &bytes.Buffer{}, wordsDeps(),
	)
	if code != usageExitCode {
		t.Errorf("want exit %d for positional args, got %d", usageExitCode, code)
	}
}

func TestRun_WordsBadOutputFormat(t *testing.T) {
	code := Run(context.Background(),
		[]string{"words", "--book", "1", "--chapter", "1", "--verse", "1", "--output", "xml"},
		&bytes.Buffer{}, &bytes.Buffer{}, Dependencies{},
	)
	if code != usageExitCode {
		t.Errorf("want exit %d for bad format, got %d", usageExitCode, code)
	}
}

func TestRun_WordsFetchError(t *testing.T) {
	deps := Dependencies{WordAnalysisFetcher: &fakeWordAnalysisFetcher{err: errors.New("network error")}}
	code := Run(context.Background(),
		[]string{"words", "--book", "1", "--chapter", "1", "--verse", "1"},
		&bytes.Buffer{}, &bytes.Buffer{}, deps,
	)
	if code != 1 {
		t.Errorf("want exit 1 for fetch error, got %d", code)
	}
}

func TestRun_WordsHelp(t *testing.T) {
	code := Run(context.Background(),
		[]string{"words", "--help"},
		&bytes.Buffer{}, &bytes.Buffer{}, Dependencies{},
	)
	if code != 0 {
		t.Errorf("want exit 0 for words --help, got %d", code)
	}
}

// --- search tests ---

type fakeSearchFetcher struct {
	response fhl.SEResponse
	err      error
	gotQuery fhl.SEQuery
}

func (f *fakeSearchFetcher) FetchSearch(_ context.Context, q fhl.SEQuery) (fhl.SEResponse, error) {
	f.gotQuery = q
	return f.response, f.err
}

func searchDeps() Dependencies {
	return Dependencies{
		SearchFetcher: &fakeSearchFetcher{
			response: fhl.SEResponse{
				Status: "success", Orig: "0", Key: "愛", RecordCount: 1,
				Records: []fhl.SearchRec{
					{ID: 23210, Chinese: "太", English: "Matt", Chapter: 3, Verse: 17, BibleText: "這是我的愛子"},
				},
			},
		},
	}
}

func TestRun_SearchSuccess_Text(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"search", "--query", "愛"},
		&stdout, &stderr, searchDeps(),
	)
	if code != 0 {
		t.Errorf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "太 3:17 這是我的愛子") {
		t.Errorf("want verse line in output, got: %q", stdout.String())
	}
}

func TestRun_SearchSuccess_JSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"search", "--query", "愛", "--output", "json"},
		&stdout, &stderr, searchDeps(),
	)
	if code != 0 {
		t.Errorf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if !strings.HasPrefix(strings.TrimSpace(stdout.String()), "{") {
		t.Errorf("want JSON object in stdout, got: %q", stdout.String())
	}
}

func TestRun_SearchDefaultsAndBookRange(t *testing.T) {
	fake := &fakeSearchFetcher{response: fhl.SEResponse{Status: "success", Orig: "1", RecordCount: 0, Records: []fhl.SearchRec{}}}
	code := Run(context.Background(),
		[]string{"search", "--query", "26", "--orig", "greek", "--from-book", "40", "--to-book", "66"},
		&bytes.Buffer{}, &bytes.Buffer{}, Dependencies{SearchFetcher: fake},
	)
	if code != 0 {
		t.Fatalf("want exit 0, got %d", code)
	}
	q := fake.gotQuery
	if q.Version != "unv" || q.Limit != 100 || q.Orig != fhl.SearchGreek ||
		q.Range != fhl.SearchRangeBooks || q.RangeFrom != 40 || q.RangeTo != 66 {
		t.Errorf("unexpected query: %+v", q)
	}
}

func TestRun_SearchUsageErrors(t *testing.T) {
	tests := [][]string{
		{"search"}, // missing --query
		{"search", "--query", ""},
		{"search", "--query", "愛", "--orig", "latin"},
		{"search", "--query", "agape", "--orig", "greek"},
		{"search", "--query", "愛", "--range", "middle"},
		{"search", "--query", "愛", "--from-book", "40"},                                     // missing --to-book
		{"search", "--query", "愛", "--to-book", "66"},                                       // missing --from-book
		{"search", "--query", "愛", "--range", "nt", "--from-book", "40", "--to-book", "66"}, // conflict
		{"search", "--query", "愛", "--from-book", "66", "--to-book", "40"},                  // reversed
		{"search", "--query", "愛", "--count-only", "--index-only"},
		{"search", "--query", "愛", "--count-by-book", "--count-by-chapter"},
		{"search", "--query", "愛", "--count-by-book", "--count-only"},
		{"search", "--query", "愛", "--top-books", "3", "--limit", "10"},
		{"search", "--query", "愛", "--top-chapters", "3", "--offset", "10"},
		{"search", "--query", "愛", "--top-books", "0"},
		{"search", "--query", "愛", "--limit", "-1"},
		{"search", "--query", "愛", "--output", "xml"},
		{"search", "--query", "愛", "extra"},
	}
	for _, args := range tests {
		code := Run(context.Background(), args, &bytes.Buffer{}, &bytes.Buffer{}, searchDeps())
		if code != usageExitCode {
			t.Errorf("args %v: want exit %d, got %d", args, usageExitCode, code)
		}
	}
}

func TestRun_SearchAggregate(t *testing.T) {
	fake := &fakeSearchFetcher{response: fhl.SEResponse{
		Status: "success", Orig: "0", Key: "神", RecordCount: 4007, TotalCount: 4007,
		CountMethod: "distinct_bible_verse",
		Aggregate: &fhl.SearchAggregate{Mode: "count_by_book", Counts: []fhl.AggregateCount{
			{BookID: 1, Engs: "Gen", Chinese: "創", Name: "創世記", Count: 204},
		}},
	}}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"search", "--query", "神", "--count-by-book"},
		&stdout, &stderr, Dependencies{SearchFetcher: fake},
	)
	if code != 0 {
		t.Fatalf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if fake.gotQuery.Limit != 0 || !fake.gotQuery.Aggregate.CountByBook {
		t.Errorf("unexpected aggregate query: %+v", fake.gotQuery)
	}
	if !strings.Contains(stdout.String(), "共 4007 筆") || !strings.Contains(stdout.String(), "1. 創世記 (Gen) 204") {
		t.Errorf("unexpected aggregate output: %q", stdout.String())
	}
}

func TestRun_SearchFetchError(t *testing.T) {
	deps := Dependencies{SearchFetcher: &fakeSearchFetcher{err: errors.New("network error")}}
	code := Run(context.Background(),
		[]string{"search", "--query", "愛"},
		&bytes.Buffer{}, &bytes.Buffer{}, deps,
	)
	if code != 1 {
		t.Errorf("want exit 1 for fetch error, got %d", code)
	}
}

func TestRun_SearchHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"search", "--help"},
		&stdout, &stderr, Dependencies{},
	)
	if code != 0 {
		t.Errorf("want exit 0 for search --help, got %d", code)
	}
	if !strings.Contains(stderr.String(), "--query") {
		t.Errorf("help must list --query flag, got: %q", stderr.String())
	}
}

// --- commentary-search tests ---

type fakeCommentarySearchFetcher struct {
	response fhl.SSCResponse
	err      error
	gotQuery fhl.SSCQuery
}

func (f *fakeCommentarySearchFetcher) FetchCommentarySearch(_ context.Context, q fhl.SSCQuery) (fhl.SSCResponse, error) {
	f.gotQuery = q
	return f.response, f.err
}

func commentarySearchDeps() Dependencies {
	return Dependencies{
		CommentarySearchFetcher: &fakeCommentarySearchFetcher{
			response: fhl.SSCResponse{
				Status: "success", RecordCount: 1,
				Records: []fhl.CommentarySearchRec{
					{Title: "馬可福音 1章29節 到 1章31節", Tag: 3, BookName: "信望愛站註釋",
						ChineseF: "馬可福音", Engs: "Mark", BeginChapter: 1, BeginVerse: 29, EndChapter: 1, EndVerse: 31},
				},
			},
		},
	}
}

func TestRun_CommentarySearchSuccess_Text(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"commentary-search", "--query", "恩典"},
		&stdout, &stderr, commentarySearchDeps(),
	)
	if code != 0 {
		t.Errorf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "共 1 筆，顯示 1–1") ||
		!strings.Contains(out, "馬可福音 1章29節 到 1章31節 [信望愛站註釋]") ||
		!strings.Contains(out, "取內文範例：fhl-bible-go commentary --book 41 --chapter 1 --verse 29 --source 3") {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestRun_CommentarySearchDefaultSourceAndPaging(t *testing.T) {
	fake := &fakeCommentarySearchFetcher{response: fhl.SSCResponse{Status: "success", RecordCount: 0}}
	code := Run(context.Background(),
		[]string{"commentary-search", "--query", "恩典", "--limit", "0", "--offset", "10", "--output", "json"},
		&bytes.Buffer{}, &bytes.Buffer{}, Dependencies{CommentarySearchFetcher: fake},
	)
	if code != 0 {
		t.Fatalf("want exit 0, got %d", code)
	}
	if len(fake.gotQuery.Sources) != 1 || fake.gotQuery.Sources[0] != 3 {
		t.Errorf("default source must be [3], got %v", fake.gotQuery.Sources)
	}
}

func TestRun_CommentarySearchUsageErrors(t *testing.T) {
	tests := [][]string{
		{"commentary-search"}, // missing --query
		{"commentary-search", "--query", "恩典", "--limit", "501"},
		{"commentary-search", "--query", "恩典", "--limit", "-1"},
		{"commentary-search", "--query", "恩典", "--offset", "-1"},
		{"commentary-search", "--query", "恩典", "--source", "3,3"},
		{"commentary-search", "--query", "恩典", "--source", ""},
		{"commentary-search", "--query", "恩典", "--source", "x"},
		{"commentary-search", "--query", "恩典", "--output", "xml"},
		{"commentary-search", "--query", "恩典", "extra"},
	}
	for _, args := range tests {
		code := Run(context.Background(), args, &bytes.Buffer{}, &bytes.Buffer{}, commentarySearchDeps())
		if code != usageExitCode {
			t.Errorf("args %v: want exit %d, got %d", args, usageExitCode, code)
		}
	}
}

func TestRun_CommentarySearchTooMany(t *testing.T) {
	deps := Dependencies{CommentarySearchFetcher: &fakeCommentarySearchFetcher{
		err: fhl.ErrCommentarySearchTooMany,
	}}
	var stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"commentary-search", "--query", "神"},
		&bytes.Buffer{}, &stderr, deps,
	)
	if code != 1 {
		t.Errorf("want exit 1, got %d", code)
	}
}

func TestRun_CommentarySearchHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"commentary-search", "--help"},
		&stdout, &stderr, Dependencies{},
	)
	if code != 0 {
		t.Errorf("want exit 0 for commentary-search --help, got %d", code)
	}
	if !strings.Contains(stderr.String(), "default 3") {
		t.Errorf("help must state default source 3, got: %q", stderr.String())
	}
}

type fakeDictFetcher struct {
	response fhl.SDResponse
	err      error
	last     fhl.SDQuery
}

func (f *fakeDictFetcher) FetchDict(_ context.Context, q fhl.SDQuery) (fhl.SDResponse, error) {
	f.last = q
	return f.response, f.err
}

func dictDeps() Dependencies {
	return Dependencies{
		DictFetcher: &fakeDictFetcher{
			response: fhl.SDResponse{
				Status:      "success",
				RecordCount: 1,
				Records: []fhl.DictRec{{
					SN: "00026", DicText: "愛", DicType: fhl.DictNT, Original: "ἀγάπη",
				}},
			},
		},
	}
}

func TestRun_DictSuccess_Text(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"dict", "--sn", "26"},
		&stdout, &stderr, dictDeps(),
	)
	if code != 0 {
		t.Errorf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "ἀγάπη") {
		t.Errorf("want original word in output, got: %q", stdout.String())
	}
}

func TestRun_DictSuccess_OT_JSON(t *testing.T) {
	fake := &fakeDictFetcher{response: fhl.SDResponse{Status: "success", RecordCount: 0}}
	var stdout bytes.Buffer
	code := Run(context.Background(),
		[]string{"dict", "--sn", "7225", "--testament", "ot", "--output", "json"},
		&stdout, &bytes.Buffer{}, Dependencies{DictFetcher: fake},
	)
	if code != 0 {
		t.Errorf("want exit 0, got %d", code)
	}
	if fake.last.Testament != fhl.DictOT || fake.last.SN != 7225 {
		t.Errorf("unexpected query %+v", fake.last)
	}
	if !strings.HasPrefix(strings.TrimSpace(stdout.String()), "{") {
		t.Errorf("want JSON object, got: %q", stdout.String())
	}
}

func TestRun_DictNotFound_ExitZero(t *testing.T) {
	deps := Dependencies{DictFetcher: &fakeDictFetcher{
		response: fhl.SDResponse{Status: "success", RecordCount: 0}}}
	var stdout bytes.Buffer
	code := Run(context.Background(),
		[]string{"dict", "--sn", "99999"}, &stdout, &bytes.Buffer{}, deps)
	if code != 0 {
		t.Errorf("want exit 0 for not found, got %d", code)
	}
	if !strings.Contains(stdout.String(), "查無") {
		t.Errorf("want not-found message, got: %q", stdout.String())
	}
}

func TestRun_DictInvalidArgs(t *testing.T) {
	tests := [][]string{
		{"dict"},              // missing --sn
		{"dict", "--sn", "0"}, // sn not positive
		{"dict", "--sn", "26", "--testament", "xx"},  // bad testament
		{"dict", "--sn", "H26", "--testament", "nt"}, // prefix/testament conflict
		{"dict", "--sn", "G26", "--testament", "ot"}, // prefix/testament conflict
		{"dict", "--sn", "X26"},                      // bad prefix
		{"dict", "--sn", "G"},                        // missing number
		{"dict", "--sn", "G0"},                       // not positive
		{"dict", "--sn", "-26"},                      // negative
		{"dict", "--sn", "26", "--output", "yaml"},   // bad format
		{"dict", "--sn", "26", "extra"},              // positional
	}
	for _, args := range tests {
		code := Run(context.Background(), args, &bytes.Buffer{}, &bytes.Buffer{}, Dependencies{})
		if code != usageExitCode {
			t.Errorf("%v: want exit %d, got %d", args, usageExitCode, code)
		}
	}
}

func TestRun_DictFetchError(t *testing.T) {
	deps := Dependencies{DictFetcher: &fakeDictFetcher{err: errors.New("network error")}}
	code := Run(context.Background(),
		[]string{"dict", "--sn", "26"}, &bytes.Buffer{}, &bytes.Buffer{}, deps)
	if code != 1 {
		t.Errorf("want exit 1 for fetch error, got %d", code)
	}
}

func TestRun_DictHelp(t *testing.T) {
	code := Run(context.Background(),
		[]string{"dict", "--help"}, &bytes.Buffer{}, &bytes.Buffer{}, Dependencies{})
	if code != 0 {
		t.Errorf("want exit 0 for dict --help, got %d", code)
	}
}

func TestRun_DictPrefixSelectsTestament(t *testing.T) {
	for _, tc := range []struct {
		args      []string
		testament int
		sn        int
	}{
		{[]string{"dict", "--sn", "G26"}, fhl.DictNT, 26},
		{[]string{"dict", "--sn", "h26"}, fhl.DictOT, 26},
		{[]string{"dict", "--sn", "H26", "--testament", "ot"}, fhl.DictOT, 26},
		{[]string{"dict", "--sn", "26"}, fhl.DictNT, 26},
	} {
		fake := &fakeDictFetcher{response: fhl.SDResponse{Status: "success", RecordCount: 0}}
		code := Run(context.Background(), tc.args, &bytes.Buffer{}, &bytes.Buffer{},
			Dependencies{DictFetcher: fake})
		if code != 0 {
			t.Errorf("%v: want exit 0, got %d", tc.args, code)
		}
		if fake.last.Testament != tc.testament || fake.last.SN != tc.sn {
			t.Errorf("%v: query = %+v, want testament %d sn %d", tc.args, fake.last, tc.testament, tc.sn)
		}
	}
}

func TestRun_CommentarySourceFlag(t *testing.T) {
	fake := &fakeCommentaryFetcher{response: fhl.SCResponse{
		Status: "success", RecordCount: 1,
		Records: []fhl.CommentaryRec{{Title: "串珠", BookName: "串珠", ComText: "創 1:2"}},
	}}
	var stdout bytes.Buffer
	code := Run(context.Background(),
		[]string{"commentary", "--book", "1", "--chapter", "1", "--verse", "2", "--source", "3,4"},
		&stdout, &bytes.Buffer{}, Dependencies{CommentaryFetcher: fake})
	if code != 0 {
		t.Errorf("want exit 0, got %d", code)
	}
	if len(fake.last.Sources) != 2 || fake.last.Sources[0] != 3 || fake.last.Sources[1] != 4 {
		t.Errorf("unexpected sources %+v", fake.last.Sources)
	}
}

func TestRun_CommentaryListSources(t *testing.T) {
	fake := &fakeCommentaryFetcher{sourcesResponse: fhl.SCValidBookResponse{
		Status: "success", RecordCount: 2,
		Records: []fhl.CommentarySource{{ID: 3, Name: "信望愛站註釋"}, {ID: 4, Name: "串珠"}},
	}}
	var stdout bytes.Buffer
	code := Run(context.Background(),
		[]string{"commentary", "--list-sources"},
		&stdout, &bytes.Buffer{}, Dependencies{CommentaryFetcher: fake})
	if code != 0 {
		t.Errorf("want exit 0, got %d", code)
	}
	if !strings.Contains(stdout.String(), "串珠") || !strings.Contains(stdout.String(), "4") {
		t.Errorf("want source list, got: %q", stdout.String())
	}
}

func TestRun_CommentarySourceInvalidArgs(t *testing.T) {
	tests := [][]string{
		{"commentary", "--book", "1", "--chapter", "1", "--source", "3,3"}, // duplicate
		{"commentary", "--book", "1", "--chapter", "1", "--source", "0"},   // not positive
		{"commentary", "--book", "1", "--chapter", "1", "--source", "a"},   // not a number
		{"commentary", "--list-sources", "--source", "4"},                  // conflict
		{"commentary", "--list-sources", "--book", "1"},                    // conflict
		{"commentary", "--list-sources", "--chapter", "1"},                 // conflict
	}
	for _, args := range tests {
		code := Run(context.Background(), args, &bytes.Buffer{}, &bytes.Buffer{}, commentaryDeps())
		if code != usageExitCode {
			t.Errorf("%v: want exit %d, got %d", args, usageExitCode, code)
		}
	}
}

func TestRun_Versions_Text(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"versions"}, &stdout, &stderr, Dependencies{})
	if code != 0 {
		t.Fatalf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{"[中文譯本]", "[英文]", "niv2011", "org"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestRun_Versions_JSONAndCategory(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"versions", "--category", "英文", "--output", "json"}, &stdout, &stderr, Dependencies{})
	if code != 0 {
		t.Fatalf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, `"code": "niv2011"`) || strings.Contains(out, `"code": "unv"`) {
		t.Errorf("unexpected filtered JSON: %q", out)
	}
}

func TestRun_Versions_BadCategory(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"versions", "--category", "火星文"}, &stdout, &stderr, Dependencies{})
	if code != usageExitCode {
		t.Errorf("want exit %d, got %d", usageExitCode, code)
	}
	if !strings.Contains(stderr.String(), "中文譯本") {
		t.Errorf("error should list valid categories, got: %q", stderr.String())
	}
}

func TestRun_VersionFlag(t *testing.T) {
	for _, arg := range []string{"--version", "-v"} {
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{arg}, &stdout, &stderr, Dependencies{})
		if code != 0 {
			t.Errorf("%s: exit code = %d, want 0 (stderr: %s)", arg, code, stderr.String())
		}
		out := stdout.String()
		if !strings.HasPrefix(out, "fhl-bible-go ") || !strings.Contains(out, "go1.") {
			t.Errorf("%s: unexpected output %q", arg, out)
		}
	}
}

// --- topic tests ---

type fakeTopicFetcher struct {
	response fhl.STResponse
	err      error
	gotQuery fhl.STQuery
}

func (f *fakeTopicFetcher) FetchTopic(_ context.Context, q fhl.STQuery) (fhl.STResponse, error) {
	f.gotQuery = q
	return f.response, f.err
}

func topicDeps() Dependencies {
	return Dependencies{
		TopicFetcher: &fakeTopicFetcher{
			response: fhl.STResponse{
				Status: "success", RecordCount: 1,
				Records: []fhl.TopicRec{
					{Book: 2, ID: "T0000191", Topic: "信心", Text: " - 是所望之事的實底\r\n     #來 11:1|"},
				},
			},
		},
	}
}

func TestRun_TopicQueryDefaultBook(t *testing.T) {
	fake := &fakeTopicFetcher{response: fhl.STResponse{Status: "success", RecordCount: 1,
		Records: []fhl.TopicRec{{Book: 2, ID: "T0000191", Topic: "信心", Text: " - 實底 #來 11:1|"}}}}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"topic", "--query", "信心"},
		&stdout, &stderr, Dependencies{TopicFetcher: fake},
	)
	if code != 0 {
		t.Fatalf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if fake.gotQuery.Book != fhl.TopicTorreyZH || fake.gotQuery.Keyword != "信心" {
		t.Errorf("default book must be torrey-zh, got %+v", fake.gotQuery)
	}
	out := stdout.String()
	if !strings.Contains(out, "共 1 筆，顯示 1–1") ||
		!strings.Contains(out, "T0000191 信心 [torrey-zh]") ||
		!strings.Contains(out, "#來 11:1|") {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestRun_TopicListIndexOnly(t *testing.T) {
	fake := &fakeTopicFetcher{response: fhl.STResponse{Status: "success", RecordCount: 2,
		Records: []fhl.TopicRec{
			{Book: 0, ID: "T0000628", Topic: "Zebulun, The Tribe of"},
			{Book: 0, ID: "T0000627", Topic: "Zeal"},
		}}}
	var stdout bytes.Buffer
	code := Run(context.Background(),
		[]string{"topic", "--list", "--book", "torrey-en", "--limit", "1"},
		&stdout, &bytes.Buffer{}, Dependencies{TopicFetcher: fake},
	)
	if code != 0 {
		t.Fatalf("want exit 0, got %d", code)
	}
	if !fake.gotQuery.List || fake.gotQuery.Book != fhl.TopicTorreyEN {
		t.Errorf("unexpected query: %+v", fake.gotQuery)
	}
	out := stdout.String()
	if !strings.Contains(out, "共 2 筆，顯示 1–1") || !strings.Contains(out, "T0000628 Zebulun") ||
		strings.Contains(out, "Zeal") {
		t.Errorf("unexpected list output: %q", out)
	}
}

func TestRun_TopicUsageErrors(t *testing.T) {
	tests := [][]string{
		{"topic"}, // no mode
		{"topic", "--query", "信心", "--id", "191"},      // two modes
		{"topic", "--query", "信心", "--list"},           // two modes
		{"topic", "--id", "191", "--list"},             // two modes
		{"topic", "--query", "信心", "--book", "torrey"}, // unknown book
		{"topic", "--query", "信心", "--limit", "-1"},    // negative limit
		{"topic", "--query", "信心", "--offset", "-1"},   // negative offset
		{"topic", "--query", "信心", "--output", "xml"},  // bad format
		{"topic", "--query", "信心", "extra"},            // positional
	}
	for _, args := range tests {
		code := Run(context.Background(), args, &bytes.Buffer{}, &bytes.Buffer{}, topicDeps())
		if code != usageExitCode {
			t.Errorf("args %v: want exit %d, got %d", args, usageExitCode, code)
		}
	}
}

func TestRun_TopicHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"topic", "--help"},
		&stdout, &stderr, Dependencies{},
	)
	if code != 0 {
		t.Errorf("want exit 0 for topic --help, got %d", code)
	}
	if !strings.Contains(stderr.String(), "--book all") ||
		!strings.Contains(stderr.String(), "torrey-zh") {
		t.Errorf("help must explain default book and all, got: %q", stderr.String())
	}
}

type fakeReferenceFetcher struct {
	response fhl.QSBResponse
	err      error
	gotQuery fhl.QSBQuery
}

func (f *fakeReferenceFetcher) FetchReference(_ context.Context, q fhl.QSBQuery) (fhl.QSBResponse, error) {
	f.gotQuery = q
	return f.response, f.err
}

func refDeps() (Dependencies, *fakeReferenceFetcher) {
	fake := &fakeReferenceFetcher{response: fhl.QSBResponse{
		Status: "success", RecordCount: 1,
		Records: []fhl.Verse{{English: "John", Chinese: "約", Chapter: 3, Verse: 16, BibleText: "神愛世人"}},
	}}
	return Dependencies{ReferenceFetcher: fake}, fake
}

func TestRun_VerseRefSuccess(t *testing.T) {
	deps, fake := refDeps()
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"verse", "--ref", "約 3:16"}, &stdout, &stderr, deps)
	if code != 0 {
		t.Fatalf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "約 3:16 神愛世人") {
		t.Errorf("want ref verse in stdout, got: %q", stdout.String())
	}
	if fake.gotQuery.Ref != "約 3:16" {
		t.Errorf("fetcher got ref %q", fake.gotQuery.Ref)
	}
}

func TestRun_VerseRefNotFoundHint(t *testing.T) {
	deps := Dependencies{ReferenceFetcher: &fakeReferenceFetcher{
		response: fhl.QSBResponse{Status: "success", RecordCount: 0}}}
	var stdout bytes.Buffer
	code := Run(context.Background(), []string{"verse", "--ref", "約翰福音 3:16"}, &stdout, &bytes.Buffer{}, deps)
	if code != 0 {
		t.Errorf("want exit 0 for not found, got %d", code)
	}
	if !strings.Contains(stdout.String(), "約 3:16") || !strings.Contains(stdout.String(), "John 3:16") {
		t.Errorf("want friendly hint, got: %q", stdout.String())
	}
}

func TestRun_VerseRefConflicts(t *testing.T) {
	deps, _ := refDeps()
	for _, args := range [][]string{
		{"verse", "--ref", "約 3:16", "--book", "43"},
		{"verse", "--ref", "約 3:16", "--chapter", "3"},
		{"verse", "--ref", "約 3:16", "--verse", "16"},
		{"verse", "--ref", "約 3:16", "--strong"},
		{"verse", "--ref", "約 3:16", "--simplified"},
	} {
		var stderr bytes.Buffer
		code := Run(context.Background(), args, &bytes.Buffer{}, &stderr, deps)
		if code != usageExitCode {
			t.Errorf("%v: want exit %d, got %d", args, usageExitCode, code)
		}
	}
}

type fakeDictKeywordFetcher struct {
	response fhl.DictKeywordResponse
	last     fhl.DictKeywordQuery
}

func (f *fakeDictKeywordFetcher) FetchDictKeyword(_ context.Context, q fhl.DictKeywordQuery) (fhl.DictKeywordResponse, error) {
	f.last = q
	return f.response, nil
}

func TestRun_DictKeyword(t *testing.T) {
	fake := &fakeDictKeywordFetcher{response: fhl.DictKeywordResponse{
		Testament: fhl.DictNT, Keyword: "愛",
		Sections: []fhl.DictKeywordSection{{Source: "fhl-zh", Name: "信望愛中文新約字典", Total: 1,
			Entries: []fhl.DictKeywordEntry{{SN: "00026", Summary: "26 agape 愛"}}}},
	}}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"dict", "--keyword", "愛", "--limit", "3"},
		&stdout, &stderr, Dependencies{DictKeywordFetcher: fake})
	if code != 0 || !strings.Contains(stdout.String(), "G00026") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if fake.last.Keyword != "愛" || fake.last.Testament != fhl.DictNT {
		t.Fatalf("query = %+v", fake.last)
	}
}

func TestRun_DictKeywordInvalidArgs(t *testing.T) {
	for _, args := range [][]string{
		{"dict", "--keyword", "愛", "--sn", "G26"},
		{"dict", "--keyword", "愛", "--simplified"},
		{"dict", "--keyword", "愛", "--limit", "-1"},
		{"dict"},
	} {
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), args, &stdout, &stderr, Dependencies{})
		if code != usageExitCode {
			t.Errorf("args %v: code = %d, want %d (stderr %q)", args, code, usageExitCode, stderr.String())
		}
	}
}

type fakeDictTopFetcher struct {
	response fhl.DictTopResponse
	last     fhl.DictTopQuery
}

func (f *fakeDictTopFetcher) FetchDictTop(_ context.Context, q fhl.DictTopQuery) (fhl.DictTopResponse, error) {
	f.last = q
	return f.response, nil
}

func TestRun_DictTop(t *testing.T) {
	fake := &fakeDictTopFetcher{response: fhl.DictTopResponse{
		Testament: fhl.DictNT, Top: 2,
		Entries: []fhl.DictTopEntry{
			{Rank: 1, Word: "ὁ ἡ τό", Gloss: "視情況翻譯", Count: 20067},
			{Rank: 2, Word: "καί", Gloss: "並且", Count: 9082},
		},
	}}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"dict", "--top", "2"},
		&stdout, &stderr, Dependencies{DictTopFetcher: fake})
	if code != 0 || !strings.Contains(stdout.String(), "新約希臘文") || !strings.Contains(stdout.String(), "20067") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if fake.last.Top != 2 || fake.last.Testament != fhl.DictNT {
		t.Fatalf("query = %+v", fake.last)
	}
}

func TestRun_DictTopInvalidArgs(t *testing.T) {
	for _, args := range [][]string{
		{"dict", "--top", "2000"},
		{"dict", "--top", "0"},
		{"dict", "--top", "5", "--sn", "G26"},
		{"dict", "--top", "5", "--keyword", "愛"},
		{"dict", "--top", "5", "--simplified"},
	} {
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), args, &stdout, &stderr, Dependencies{})
		if code != usageExitCode {
			t.Errorf("args %v: code = %d, want %d (stderr %q)", args, code, usageExitCode, stderr.String())
		}
	}
}

// --- apocrypha tests ---

type fakeApocryphaFetcher struct {
	readResponse   fhl.QSubResponse
	searchResponse fhl.SESubResponse
	err            error
	gotRead        fhl.QSubQuery
	gotSearch      fhl.SESubQuery
}

func (f *fakeApocryphaFetcher) FetchApocrypha(_ context.Context, q fhl.QSubQuery) (fhl.QSubResponse, error) {
	f.gotRead = q
	return f.readResponse, f.err
}

func (f *fakeApocryphaFetcher) FetchApocryphaSearch(_ context.Context, q fhl.SESubQuery) (fhl.SESubResponse, error) {
	f.gotSearch = q
	return f.searchResponse, f.err
}

func apocryphaDeps() Dependencies {
	return Dependencies{ApocryphaFetcher: &fakeApocryphaFetcher{
		readResponse: fhl.QSubResponse{Status: "success", RecordCount: 1, Version: "c1933",
			Records: []fhl.ApocryphaVerse{{English: "1Mc", Chinese: "馬一", Chapter: 1, Verse: 1, BibleText: "亞歷山大之後"}}},
		searchResponse: fhl.SESubResponse{Status: "success", RecordCount: 1,
			Records: []fhl.SearchRec{{ID: 1, Chinese: "馬一", English: "1Mc", Chapter: 1, Verse: 1, BibleText: "敬畏耶和華"}}},
	}}
}

func TestRun_ApocryphaListBooks(t *testing.T) {
	var stdout bytes.Buffer
	code := Run(context.Background(), []string{"apocrypha", "--list-books"},
		&stdout, &bytes.Buffer{}, Dependencies{})
	if code != 0 {
		t.Fatalf("want exit 0, got %d", code)
	}
	out := stdout.String()
	for _, want := range []string{"馬一", "瑪喀比傳上卷", "1Mc", "斯補", "以斯帖補編", "Re"} {
		if !strings.Contains(out, want) {
			t.Errorf("list-books output missing %q: %q", want, out)
		}
	}
	if lines := strings.Count(strings.TrimRight(out, "\n"), "\n") + 1; lines != 15 {
		t.Errorf("want 15 book lines, got %d", lines)
	}
}

func TestRun_ApocryphaReadByEngs(t *testing.T) {
	fake := &fakeApocryphaFetcher{readResponse: fhl.QSubResponse{
		Status: "success", RecordCount: 1, Version: "c1933",
		Records: []fhl.ApocryphaVerse{{English: "1Mc", Chinese: "馬一", Chapter: 1, Verse: 1, BibleText: "亞歷山大之後"}},
	}}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"apocrypha", "--book", "1Mc", "--chapter", "1", "--verse", "1"},
		&stdout, &stderr, Dependencies{ApocryphaFetcher: fake})
	if code != 0 {
		t.Fatalf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if fake.gotRead.BookID != 101 || fake.gotRead.Chapter != 1 ||
		fake.gotRead.Verse != "1" || fake.gotRead.Version != "c1933" {
		t.Errorf("unexpected read query: %+v", fake.gotRead)
	}
	if !strings.Contains(stdout.String(), "馬一 1:1 亞歷山大之後") {
		t.Errorf("unexpected output: %q", stdout.String())
	}
}

func TestRun_ApocryphaSearchRangeSimplified(t *testing.T) {
	fake := &fakeApocryphaFetcher{searchResponse: fhl.SESubResponse{
		Status: "success", RecordCount: 1,
		Records: []fhl.SearchRec{{ID: 1, Chinese: "馬一", English: "1Mc", Chapter: 1, Verse: 1, BibleText: "敬畏耶和华"}},
	}}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"apocrypha", "--query", "敬畏", "--from-book", "馬一", "--to-book", "比",
			"--limit", "2", "--simplified"},
		&stdout, &stderr, Dependencies{ApocryphaFetcher: fake})
	if code != 0 {
		t.Fatalf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if fake.gotSearch.RangeFrom != 101 || fake.gotSearch.RangeTo != 103 ||
		fake.gotSearch.Limit != 2 || !fake.gotSearch.Simplified ||
		fake.gotSearch.Version != "c1933" {
		t.Errorf("unexpected search query: %+v", fake.gotSearch)
	}
	if !strings.Contains(stdout.String(), "共 1 筆") {
		t.Errorf("unexpected output: %q", stdout.String())
	}
}

func TestRun_ApocryphaUsageErrors(t *testing.T) {
	tests := [][]string{
		{"apocrypha"}, // no mode
		{"apocrypha", "--list-books", "--book", "馬一", "--chapter", "1"},       // two modes
		{"apocrypha", "--book", "馬一", "--chapter", "1", "--query", "敬畏"},      // two modes
		{"apocrypha", "--list-books", "--query", "敬畏"},                        // two modes
		{"apocrypha", "--book", "創", "--chapter", "1"},                        // unknown book
		{"apocrypha", "--book", "馬一"},                                         // chapter required
		{"apocrypha", "--book", "馬一", "--chapter", "1", "--simplified"},       // simplified read
		{"apocrypha", "--book", "馬一", "--chapter", "1", "--limit", "2"},       // search flag in read
		{"apocrypha", "--query", "敬畏", "--chapter", "1"},                      // read flag in search
		{"apocrypha", "--query", "敬畏", "--from-book", "馬一"},                   // unpaired range
		{"apocrypha", "--query", "敬畏", "--to-book", "比"},                      // unpaired range
		{"apocrypha", "--query", "敬畏", "--from-book", "比", "--to-book", "馬一"}, // from > to
		{"apocrypha", "--query", "敬畏", "--from-book", "創", "--to-book", "比"},  // unknown from-book
		{"apocrypha", "--query", "敬畏", "--count-only", "--index-only"},        // mutually exclusive
		{"apocrypha", "--query", "敬畏", "--limit", "-1"},                       // negative limit
		{"apocrypha", "--book", "馬一", "--chapter", "1", "--version", "unv"},   // bad version
		{"apocrypha", "--list-books", "--output", "xml"},                      // bad format
		{"apocrypha", "--list-books", "extra"},                                // positional
	}
	for _, args := range tests {
		code := Run(context.Background(), args, &bytes.Buffer{}, &bytes.Buffer{}, apocryphaDeps())
		if code != usageExitCode {
			t.Errorf("args %v: want exit %d, got %d", args, usageExitCode, code)
		}
	}

	// Unknown book must point at --list-books.
	var stderr bytes.Buffer
	Run(context.Background(), []string{"apocrypha", "--book", "創", "--chapter", "1"},
		&bytes.Buffer{}, &stderr, apocryphaDeps())
	if !strings.Contains(stderr.String(), "--list-books") {
		t.Errorf("unknown book error must hint --list-books, got: %q", stderr.String())
	}
	// Simplified read must explain the restriction.
	stderr.Reset()
	Run(context.Background(), []string{"apocrypha", "--book", "馬一", "--chapter", "1", "--simplified"},
		&bytes.Buffer{}, &stderr, apocryphaDeps())
	if !strings.Contains(stderr.String(), "--simplified") || !strings.Contains(stderr.String(), "--query") {
		t.Errorf("simplified read error must explain search-only, got: %q", stderr.String())
	}
}

func TestRun_ApocryphaHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"apocrypha", "--help"},
		&stdout, &stderr, Dependencies{})
	if code != 0 {
		t.Errorf("want exit 0 for apocrypha --help, got %d", code)
	}
	for _, want := range []string{"--list-books", "馬一", "c1933", "chdc", "--simplified"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("help must mention %q, got: %q", want, stderr.String())
		}
	}
}

func TestRun_ApocryphaCountOnlyNoDefaultLimit(t *testing.T) {
	// sesub.php caps record_count at limit even with count_only, so the
	// CLI must not send its default limit 50 for an unqualified count.
	fake := &fakeApocryphaFetcher{searchResponse: fhl.SESubResponse{Status: "success", RecordCount: 82}}
	var stdout bytes.Buffer
	code := Run(context.Background(),
		[]string{"apocrypha", "--query", "敬畏", "--count-only"},
		&stdout, &bytes.Buffer{}, Dependencies{ApocryphaFetcher: fake})
	if code != 0 {
		t.Fatalf("want exit 0, got %d", code)
	}
	if fake.gotSearch.Limit != 0 || !fake.gotSearch.CountOnly {
		t.Errorf("count-only must omit the default limit, got %+v", fake.gotSearch)
	}
	if stdout.String() != "82\n" {
		t.Errorf("unexpected count output: %q", stdout.String())
	}
}

// --- apostolic-fathers tests ---

type fakeAFFetcher struct {
	readResponse   fhl.QAFResponse
	searchResponse fhl.SEAFResponse
	gotRead        fhl.QAFQuery
	gotSearch      fhl.SEAFQuery
}

func (f *fakeAFFetcher) FetchApostolicFathers(_ context.Context, q fhl.QAFQuery) (fhl.QAFResponse, error) {
	f.gotRead = q
	return f.readResponse, nil
}

func (f *fakeAFFetcher) FetchApostolicFathersSearch(_ context.Context, q fhl.SEAFQuery) (fhl.SEAFResponse, error) {
	f.gotSearch = q
	return f.searchResponse, nil
}

func afDeps() Dependencies {
	return Dependencies{ApostolicFathersFetcher: &fakeAFFetcher{
		readResponse: fhl.QAFResponse{Status: "success", RecordCount: 1, Version: "afhuang",
			Records: []fhl.ApostolicFathersVerse{{English: "1 Clem.", Chinese: "革利免一書", Chapter: 1, Verse: 1, BibleText: "弟兄們"}}},
		searchResponse: fhl.SEAFResponse{Status: "success", RecordCount: 1,
			Records: []fhl.SearchRec{{ID: 0, Chinese: "黑馬牧人書", English: "Herm.", Chapter: 0, Verse: 0, BibleText: "導論"}}},
	}}
}

func TestRun_ApostolicFathersModes(t *testing.T) {
	var stdout bytes.Buffer
	code := Run(context.Background(), []string{"apostolic-fathers", "--list-books"},
		&stdout, &bytes.Buffer{}, afDeps())
	if code != 0 || !strings.Contains(stdout.String(), "十二使徒遺訓") {
		t.Errorf("list-books: code %d out %q", code, stdout.String())
	}
	stdout.Reset()
	code = Run(context.Background(),
		[]string{"apostolic-fathers", "--book", "1 Clem.", "--chapter", "1", "--verse", "1", "--simplified"},
		&stdout, &bytes.Buffer{}, afDeps())
	if code != 0 || !strings.Contains(stdout.String(), "弟兄們") {
		t.Errorf("read: code %d out %q", code, stdout.String())
	}
	stdout.Reset()
	code = Run(context.Background(),
		[]string{"apostolic-fathers", "--query", "敬畏", "--limit", "2"},
		&stdout, &bytes.Buffer{}, afDeps())
	if code != 0 || !strings.Contains(stdout.String(), "整卷導論") {
		t.Errorf("search: code %d out %q", code, stdout.String())
	}
}

func TestRun_ApostolicFathersInvalidArgs(t *testing.T) {
	for _, args := range [][]string{
		{"apostolic-fathers"},
		{"apostolic-fathers", "--list-books", "--book", "革利免一書", "--chapter", "1"},
		{"apostolic-fathers", "--book", "創", "--chapter", "1"},
		{"apostolic-fathers", "--book", "革利免一書"},
		{"apostolic-fathers", "--book", "革利免一書", "--chapter", "1", "--limit", "2"},
		{"apostolic-fathers", "--query", "敬畏", "--chapter", "1"},
		{"apostolic-fathers", "--query", "敬畏", "--from-book", "革利免一書"},
		{"apostolic-fathers", "--query", "敬畏", "--from-book", "十二使徒遺訓", "--to-book", "革利免一書"},
		{"apostolic-fathers", "--list-books", "--simplified"},
	} {
		code := Run(context.Background(), args, &bytes.Buffer{}, &bytes.Buffer{}, afDeps())
		if code != usageExitCode {
			t.Errorf("args %v: want exit %d, got %d", args, usageExitCode, code)
		}
	}
	var stderr bytes.Buffer
	Run(context.Background(), []string{"apostolic-fathers", "--book", "創", "--chapter", "1"},
		&bytes.Buffer{}, &stderr, afDeps())
	if !strings.Contains(stderr.String(), "--list-books") {
		t.Errorf("unknown book must hint --list-books: %q", stderr.String())
	}
}

// --- places tests ---

type fakePlacesFetcher struct {
	response fhl.SObjResponse
	err      error
	gotQuery fhl.SObjQuery
}

func (f *fakePlacesFetcher) FetchPlaces(_ context.Context, q fhl.SObjQuery) (fhl.SObjResponse, error) {
	f.gotQuery = q
	return f.response, f.err
}

func placesDeps() (Dependencies, *fakePlacesFetcher) {
	fake := &fakePlacesFetcher{response: fhl.SObjResponse{
		RecordCount: 2,
		Records: []fhl.PlaceRec{
			{ID: 101, EName: "Bethlehem", MName: "Beit Lahm", CName: "伯利恆",
				ObjPath: "31.705,35.202", Exp5: "大衛的故鄉", IsSite: 1, HasCollect: 1},
			{ID: 103, EName: "bread", CName: "餅", IsSite: 0},
		},
	}}
	return Dependencies{PlacesFetcher: fake}, fake
}

func TestRun_PlacesByIDAndName(t *testing.T) {
	for _, book := range []string{"8", "得", "Ruth"} {
		deps, fake := placesDeps()
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(),
			[]string{"places", "--book", book, "--chapter", "1", "--verse", "2"},
			&stdout, &stderr, deps)
		if code != 0 {
			t.Fatalf("book %q: want exit 0, got %d; stderr: %s", book, code, stderr.String())
		}
		if fake.gotQuery.Book != 8 || fake.gotQuery.Chapter != 1 || fake.gotQuery.Verse != "2" {
			t.Errorf("book %q: unexpected query %+v", book, fake.gotQuery)
		}
		out := stdout.String()
		if !strings.Contains(out, "伯利恆 (Bethlehem)") || !strings.Contains(out, "[地點]") ||
			!strings.Contains(out, "餅 (bread) [物件]") {
			t.Errorf("book %q: unexpected output %q", book, out)
		}
	}
}

func TestRun_PlacesVerseRangeAndSitesOnly(t *testing.T) {
	deps, fake := placesDeps()
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"places", "--book", "1", "--chapter", "2", "--verse", "1-3", "--sites-only"},
		&stdout, &stderr, deps)
	if code != 0 {
		t.Fatalf("want exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if fake.gotQuery.Verse != "1-3" {
		t.Errorf("verse range must pass through, got %+v", fake.gotQuery)
	}
	out := stdout.String()
	if !strings.Contains(out, "共 1 筆") || strings.Contains(out, "餅") {
		t.Errorf("sites-only must hide objects, got %q", out)
	}

	// Comma list form.
	deps, fake = placesDeps()
	stdout.Reset()
	code = Run(context.Background(),
		[]string{"places", "--book", "8", "--chapter", "1", "--verse", "1,2", "--output", "json"},
		&stdout, &stderr, deps)
	if code != 0 || fake.gotQuery.Verse != "1,2" {
		t.Fatalf("verse list: code=%d query=%+v stderr=%s", code, fake.gotQuery, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"objpath": "31.705,35.202"`) {
		t.Errorf("JSON output must keep objpath, got %q", stdout.String())
	}
}

func TestRun_PlacesNotFound(t *testing.T) {
	deps := Dependencies{PlacesFetcher: &fakePlacesFetcher{
		response: fhl.SObjResponse{RecordCount: 0, Records: []fhl.PlaceRec{}}}}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(),
		[]string{"places", "--book", "8", "--chapter", "1", "--verse", "2"},
		&stdout, &stderr, deps)
	if code != 0 {
		t.Fatalf("not-found must exit 0, got %d; stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "查無地點或物件資料") {
		t.Errorf("want friendly not-found message, got %q", stdout.String())
	}
}

func TestRun_PlacesUsageErrors(t *testing.T) {
	tests := [][]string{
		{"places"},                // no book/chapter
		{"places", "--book", "8"}, // no chapter
		{"places", "--book", "67", "--chapter", "1"},  // book ID out of range
		{"places", "--book", "路得記", "--chapter", "1"}, // unknown book name
		{"places", "--book", "8", "--chapter", "1", "--verse", "3-1"},
		{"places", "--book", "8", "--chapter", "1", "--verse", "a"},
		{"places", "--book", "8", "--chapter", "1", "--output", "xml"},
		{"places", "--book", "8", "--chapter", "1", "extra"},
	}
	for _, args := range tests {
		deps, _ := placesDeps()
		code := Run(context.Background(), args, &bytes.Buffer{}, &bytes.Buffer{}, deps)
		if code != usageExitCode {
			t.Errorf("args %v: want exit %d, got %d", args, usageExitCode, code)
		}
	}
}
