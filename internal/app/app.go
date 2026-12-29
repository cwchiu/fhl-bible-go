package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/cwchiu/fhl-bible-go/internal/buildinfo"
	"github.com/cwchiu/fhl-bible-go/internal/fhl"
	"github.com/cwchiu/fhl-bible-go/internal/mcp"
	"github.com/cwchiu/fhl-bible-go/internal/output"
)

const usageExitCode = 2

// commands lists every CLI subcommand dispatched by Run. It is the single
// source for the CLI/MCP parity guard test: each command must have a matching
// MCP tool (hyphens normalized to underscores), except "mcp" itself, which
// starts the server. The --version/-v and help flags are not subcommands and
// are intentionally absent. Adding a subcommand here without a matching MCP
// tool (or vice versa) fails TestCLIAndMCPCommandParity.
var commands = []string{
	"verse",
	"books",
	"commentary",
	"words",
	"search",
	"dict",
	"commentary-search",
	"versions",
	"topic",
	"apocrypha",
	"apostolic-fathers",
	"places",
	"measure",
	"calendar",
	"mcp",
}

// Dependencies supplies replaceable boundaries for application tests.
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
	Logger                  *slog.Logger
	Stdin                   io.Reader // nil falls back to os.Stdin (used by mcp command)
}

// Run parses args, executes the requested command, and returns a process exit code.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer, deps Dependencies) int {
	if len(args) == 0 {
		printRootUsage(stderr)
		return usageExitCode
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Fprintln(stdout, buildinfo.Line())
		return 0
	case "help", "-h", "--help":
		printRootUsage(stdout)
		return 0
	case "verse":
		return runVerse(ctx, args[1:], stdout, stderr, deps)
	case "books":
		return runBooks(args[1:], stdout, stderr)
	case "commentary":
		return runCommentary(ctx, args[1:], stdout, stderr, deps)
	case "words":
		return runWordAnalysis(ctx, args[1:], stdout, stderr, deps)
	case "search":
		return runSearch(ctx, args[1:], stdout, stderr, deps)
	case "dict":
		return runDict(ctx, args[1:], stdout, stderr, deps)
	case "commentary-search":
		return runCommentarySearch(ctx, args[1:], stdout, stderr, deps)
	case "versions":
		return runVersions(args[1:], stdout, stderr)
	case "topic":
		return runTopic(ctx, args[1:], stdout, stderr, deps)
	case "apocrypha":
		return runApocrypha(ctx, args[1:], stdout, stderr, deps)
	case "apostolic-fathers":
		return runApostolicFathers(ctx, args[1:], stdout, stderr, deps)
	case "places":
		return runPlaces(ctx, args[1:], stdout, stderr, deps)
	case "measure":
		return runMeasure(args[1:], stdout, stderr)
	case "calendar":
		return runCalendar(args[1:], stdout, stderr)
	case "mcp":
		return runMCP(ctx, args[1:], stdout, stderr, deps)
	default:
		fmt.Fprintf(stderr, "error: unknown command %q\n", args[0])
		printRootUsage(stderr)
		return usageExitCode
	}
}

func runVerse(ctx context.Context, args []string, stdout, stderr io.Writer, deps Dependencies) int {
	fs := flag.NewFlagSet("verse", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { printVerseUsage(stderr, fs) }

	book := fs.Int("book", 0, "Bible book ID (1-66, required)")
	chapter := fs.Int("chapter", 0, "Chapter number (required)")
	verse := fs.String("verse", "", "Verse expression: 1, 1-5, 1,5,6, 1-2,5,8-3 (omit for whole chapter)")
	ref := fs.String("ref", "", "Reference string via qsb.php, e.g. \"約 3:16\" or \"John 3:16-18\" (cannot combine with --book/--chapter/--verse/--strong/--simplified; simplified Chinese not supported)")
	version := fs.String("version", "nstrunv", "FHL Bible version code (run --help to see available codes)")
	strong := fs.Bool("strong", false, "Include Strong's numbers")
	simplified := fs.Bool("simplified", false, "Use simplified Chinese (default: traditional)")
	format := fs.String("output", output.FormatText, "Output format: text or json")
	timeout := fs.Duration("timeout", 15*time.Second, "Request timeout (e.g. 10s, 1m)")
	verbose := fs.Bool("verbose", false, "Write debug logs to stderr")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return usageExitCode
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "error: verse does not accept positional arguments")
		fs.Usage()
		return usageExitCode
	}
	if *format != output.FormatText && *format != output.FormatJSON {
		fmt.Fprintf(stderr, "error: unsupported output format %q\n", *format)
		return usageExitCode
	}
	if *timeout <= 0 {
		fmt.Fprintln(stderr, "error: timeout must be positive")
		return usageExitCode
	}
	if *ref != "" {
		set := map[string]bool{}
		fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
		if set["book"] || set["chapter"] || set["verse"] {
			fmt.Fprintln(stderr, "error: --ref cannot be combined with --book, --chapter, or --verse")
			return usageExitCode
		}
		if *strong {
			fmt.Fprintln(stderr, "error: --ref does not support --strong")
			return usageExitCode
		}
		if *simplified {
			fmt.Fprintln(stderr, "error: --ref does not support --simplified (simplified Chinese not supported)")
			return usageExitCode
		}
		return runVerseRef(ctx, *ref, *version, *format, *timeout, *verbose, stdout, stderr, deps)
	}

	query := fhl.QBQuery{
		Book:       *book,
		Chapter:    *chapter,
		Verse:      *verse,
		Version:    *version,
		Strong:     *strong,
		Simplified: *simplified,
	}
	if err := query.Validate(); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}

	logger := deps.Logger
	if logger == nil {
		level := slog.LevelInfo
		if *verbose {
			level = slog.LevelDebug
		}
		logger = slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level}))
	}

	fetcher := deps.Fetcher
	if fetcher == nil {
		fetcher = fhl.NewClient(nil)
	}

	reqCtx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	logger.Debug("fetching FHL qb verses", "book", query.Book, "chapter", query.Chapter, "version", query.Version)

	response, err := fetcher.Fetch(reqCtx, query)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := output.Render(stdout, *format, response); err != nil {
		fmt.Fprintf(stderr, "error: render output: %v\n", err)
		return 1
	}
	return 0
}

func runVerseRef(ctx context.Context, ref, version, format string, timeout time.Duration, verbose bool, stdout, stderr io.Writer, deps Dependencies) int {
	query := fhl.QSBQuery{Ref: ref, Version: version}
	if err := query.Validate(); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}
	logger := deps.Logger
	if logger == nil {
		level := slog.LevelInfo
		if verbose {
			level = slog.LevelDebug
		}
		logger = slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level}))
	}
	fetcher := deps.ReferenceFetcher
	if fetcher == nil {
		fetcher = fhl.NewReferenceClient(nil)
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	logger.Debug("fetching FHL qsb reference", "ref", query.Ref, "version", query.Version)
	response, err := fetcher.FetchReference(reqCtx, query)
	if err != nil {
		if errors.Is(err, fhl.ErrInvalidQSBResponse) {
			fmt.Fprintf(stderr, "error: could not parse reference %q. %s\n", ref, output.RefNotFoundHint)
			return 1
		}
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := output.RenderRef(stdout, format, response); err != nil {
		fmt.Fprintf(stderr, "error: render output: %v\n", err)
		return 1
	}
	return 0
}

func printRootUsage(w io.Writer) {
	fmt.Fprint(w, `Usage:
  fhl-bible-go <command> [flags]

Commands:
  apocrypha    Read/search apocrypha （次經） verses via FHL qsub.php/sesub.php
  apostolic-fathers  Read/search Apostolic Fathers （使徒教父） via FHL qaf.php/seaf.php
  places       List places/objects for a verse via FHL sobj.php
  measure      Convert biblical weights, measures, and money (FHL 度量衡換算表）
  calendar     Hebrew calendar months and feasts with scripture references
  books        List all 66 Bible book IDs and names
  commentary   Fetch commentary for a Bible verse from FHL sc.php
  commentary-search  Search commentary text by keyword via FHL ssc.php
  mcp          Start an MCP stdio server exposing all commands as tools
  search       Search Bible verses by keyword or Strong's number via FHL se.php
  dict         Fetch original-language dictionary entry from FHL sd.php
  verse        Fetch Bible verses from the FHL qb.php API
  versions     List Bible translation version codes by category
  topic        Look up topical Bible study entries via FHL st.php
  words        Fetch word analysis for a Bible verse from FHL qp.php

Run "fhl-bible-go <command> --help" for available flags.
Run "fhl-bible-go --version" (or -v) to show the program version.
`)
}

func runWordAnalysis(ctx context.Context, args []string, stdout, stderr io.Writer, deps Dependencies) int {
	fs := flag.NewFlagSet("words", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: fhl-bible-go words [flags]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Fetch original-language word analysis for a Bible verse from the FHL qp.php API.")
		fmt.Fprintln(stderr, "The --book flag uses the same IDs as the books command (1-66).")
		fmt.Fprintln(stderr, "Note: not all books have word analysis data available.")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}

	book := fs.Int("book", 0, "Bible book ID (1-66, required)")
	chapter := fs.Int("chapter", 0, "Chapter number (required)")
	verse := fs.Int("verse", 0, "Verse number (required, must be ≥1)")
	simplified := fs.Bool("simplified", false, "Use simplified Chinese (default: traditional)")
	format := fs.String("output", output.FormatText, "Output format: text or json")
	timeout := fs.Duration("timeout", 15*time.Second, "Request timeout (e.g. 10s, 1m)")
	verbose := fs.Bool("verbose", false, "Write debug logs to stderr")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return usageExitCode
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "error: words does not accept positional arguments")
		fs.Usage()
		return usageExitCode
	}
	if *format != output.FormatText && *format != output.FormatJSON {
		fmt.Fprintf(stderr, "error: unsupported output format %q\n", *format)
		return usageExitCode
	}
	if *timeout <= 0 {
		fmt.Fprintln(stderr, "error: timeout must be positive")
		return usageExitCode
	}

	query := fhl.QPQuery{
		Book:       *book,
		Chapter:    *chapter,
		Verse:      *verse,
		Simplified: *simplified,
	}
	if err := query.Validate(); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}

	logger := deps.Logger
	if logger == nil {
		level := slog.LevelInfo
		if *verbose {
			level = slog.LevelDebug
		}
		logger = slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level}))
	}

	fetcher := deps.WordAnalysisFetcher
	if fetcher == nil {
		fetcher = fhl.NewWordAnalysisClient(nil)
	}

	reqCtx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	logger.Debug("fetching FHL qp word analysis",
		"book", query.Book, "chapter", query.Chapter, "verse", query.Verse)

	response, err := fetcher.FetchWordAnalysis(reqCtx, query)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := output.RenderWordAnalysis(stdout, *format, response); err != nil {
		fmt.Fprintf(stderr, "error: render word analysis: %v\n", err)
		return 1
	}
	return 0
}

func runCommentary(ctx context.Context, args []string, stdout, stderr io.Writer, deps Dependencies) int {
	fs := flag.NewFlagSet("commentary", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: fhl-bible-go commentary [flags]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Fetch commentary for a Bible verse from the FHL sc.php API.")
		fmt.Fprintln(stderr, "The --book flag uses the same IDs as the books command (1-66).")
		fmt.Fprintln(stderr, "Multiple sources can be compared in one call: --source 1,2,3,4 (4 = 串珠 cross-references).")
		fmt.Fprintln(stderr, "Omitting --source returns only the default source 3 (信望愛站註釋).")
		fmt.Fprintln(stderr, "Use --list-sources to list the 7 valid commentary source IDs.")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}

	book := fs.Int("book", 0, "Bible book ID (1-66, required unless --list-sources)")
	chapter := fs.Int("chapter", 0, "Chapter number (required unless --list-sources)")
	verse := fs.Int("verse", 0, "Verse number (0 = whole chapter section, default 0)")
	source := fs.String("source", "", "Commentary source IDs, comma-separated; multiple allowed for comparison (e.g. 1,2,3,4; 4 = 串珠); omit for default source 3 only")
	listSources := fs.Bool("list-sources", false, "List the 7 valid commentary sources and exit")
	simplified := fs.Bool("simplified", false, "Use simplified Chinese (default: traditional)")
	format := fs.String("output", output.FormatText, "Output format: text or json")
	timeout := fs.Duration("timeout", 15*time.Second, "Request timeout (e.g. 10s, 1m)")
	verbose := fs.Bool("verbose", false, "Write debug logs to stderr")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return usageExitCode
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "error: commentary does not accept positional arguments")
		fs.Usage()
		return usageExitCode
	}
	if *format != output.FormatText && *format != output.FormatJSON {
		fmt.Fprintf(stderr, "error: unsupported output format %q\n", *format)
		return usageExitCode
	}
	if *timeout <= 0 {
		fmt.Fprintln(stderr, "error: timeout must be positive")
		return usageExitCode
	}

	sources, err := parseSourceIDs(*source)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}
	if *listSources && (len(sources) > 0 || *book != 0 || *chapter != 0 || *verse != 0) {
		fmt.Fprintln(stderr, "error: --list-sources cannot be combined with --source, --book, --chapter, or --verse")
		return usageExitCode
	}

	query := fhl.SCQuery{
		Book:       *book,
		Chapter:    *chapter,
		Verse:      *verse,
		Sources:    sources,
		Simplified: *simplified,
	}
	if !*listSources {
		if err := query.Validate(); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return usageExitCode
		}
	}

	logger := deps.Logger
	if logger == nil {
		level := slog.LevelInfo
		if *verbose {
			level = slog.LevelDebug
		}
		logger = slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level}))
	}

	fetcher := deps.CommentaryFetcher
	if fetcher == nil {
		fetcher = fhl.NewCommentaryClient(nil)
	}

	reqCtx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	if *listSources {
		logger.Debug("fetching FHL sc valid commentary sources")
		sourcesResponse, err := fetcher.FetchCommentarySources(reqCtx, *simplified)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		if err := output.RenderCommentarySources(stdout, *format, sourcesResponse); err != nil {
			fmt.Fprintf(stderr, "error: render output: %v\n", err)
			return 1
		}
		return 0
	}

	logger.Debug("fetching FHL sc commentary",
		"book", query.Book, "chapter", query.Chapter, "verse", query.Verse, "sources", query.Sources)

	response, err := fetcher.FetchCommentary(reqCtx, query)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := output.RenderCommentary(stdout, *format, response); err != nil {
		fmt.Fprintf(stderr, "error: render commentary: %v\n", err)
		return 1
	}
	return 0
}

// parseSourceIDs parses a comma-separated commentary source ID list such as
// "3,4". An empty string yields no sources (API default set). Duplicate IDs
// are rejected by SCQuery.Validate.
func parseSourceIDs(value string) ([]int, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	parts := strings.Split(value, ",")
	sources := make([]int, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		n, err := strconv.Atoi(part)
		if err != nil || n < 1 || strconv.Itoa(n) != part {
			return nil, fmt.Errorf("invalid source ID %q: must be comma-separated positive integers", part)
		}
		sources = append(sources, n)
	}
	return sources, nil
}

// aggregateFlags registers the aggregate-mode flags shared by the
// search, apocrypha, and apostolic-fathers subcommands.
type aggregateFlags struct {
	countByBook    *bool
	countByChapter *bool
	topBooks       *int
	topChapters    *int
}

func addAggregateFlags(fs *flag.FlagSet) aggregateFlags {
	return aggregateFlags{
		countByBook:    fs.Bool("count-by-book", false, "Aggregate: count matches per book instead of listing verses (search only; mutually exclusive with --count-only/--limit/--offset)"),
		countByChapter: fs.Bool("count-by-chapter", false, "Aggregate: count matches per chapter instead of listing verses (search only)"),
		topBooks:       fs.Int("top-books", 0, "Aggregate: only the N books with the most matches (search only)"),
		topChapters:    fs.Int("top-chapters", 0, "Aggregate: only the N chapters with the most matches (search only)"),
	}
}

// options validates the aggregate flags against the explicitly set
// flags and returns the options. Aggregate modes cannot combine with
// --count-only, --limit, or --offset; top N must be positive.
func (a aggregateFlags) options(set map[string]bool) (fhl.AggregateOptions, error) {
	options := fhl.AggregateOptions{
		CountByBook:    *a.countByBook,
		CountByChapter: *a.countByChapter,
		TopBooks:       *a.topBooks,
		TopChapters:    *a.topChapters,
	}
	if (set["top-books"] && *a.topBooks < 1) || (set["top-chapters"] && *a.topChapters < 1) {
		return options, fmt.Errorf("--top-books/--top-chapters must be positive")
	}
	if options.Mode() == fhl.AggregateNone {
		return options, nil
	}
	for _, name := range []string{"count-only", "limit", "offset"} {
		if set[name] {
			return options, fmt.Errorf("aggregate modes cannot be combined with --%s", name)
		}
	}
	return options, nil
}

func runSearch(ctx context.Context, args []string, stdout, stderr io.Writer, deps Dependencies) int {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: fhl-bible-go search [flags]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Search Bible verses by keyword or Strong's number via the FHL se.php API.")
		fmt.Fprintln(stderr, "With --orig greek or hebrew, --query must be a positive Strong's number.")
		fmt.Fprintln(stderr, "Use --from-book and --to-book together to limit the search to a book range (IDs 1-66).")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}

	queryText := fs.String("query", "", "Search keyword, or Strong's number with --orig greek/hebrew (required)")
	orig := fs.String("orig", "keyword", "Search mode: keyword, greek, or hebrew")
	version := fs.String("version", "unv", "FHL Bible version code")
	rangeName := fs.String("range", "all", "Search range: all, nt, or ot (use --from-book/--to-book for a custom range)")
	fromBook := fs.Int("from-book", 0, "First book ID 1-66 (must be used with --to-book)")
	toBook := fs.Int("to-book", 0, "Last book ID 1-66 (must be used with --from-book)")
	limit := fs.Int("limit", 100, "Maximum records to return (0 = no limit parameter, API returns all matches)")
	offset := fs.Int("offset", 0, "Records to skip")
	countOnly := fs.Bool("count-only", false, "Print only the total number of matches")
	indexOnly := fs.Bool("index-only", false, "Print only verse references, without verse text")
	aggregate := addAggregateFlags(fs)
	simplified := fs.Bool("simplified", false, "Use simplified Chinese (default: traditional)")
	format := fs.String("output", output.FormatText, "Output format: text or json")
	timeout := fs.Duration("timeout", 15*time.Second, "Request timeout (e.g. 10s, 1m)")
	verbose := fs.Bool("verbose", false, "Write debug logs to stderr")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return usageExitCode
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "error: search does not accept positional arguments")
		fs.Usage()
		return usageExitCode
	}
	if *format != output.FormatText && *format != output.FormatJSON {
		fmt.Fprintf(stderr, "error: unsupported output format %q\n", *format)
		return usageExitCode
	}
	if *timeout <= 0 {
		fmt.Fprintln(stderr, "error: timeout must be positive")
		return usageExitCode
	}

	var origCode int
	switch *orig {
	case "keyword":
		origCode = fhl.SearchKeyword
	case "greek":
		origCode = fhl.SearchGreek
	case "hebrew":
		origCode = fhl.SearchHebrew
	default:
		fmt.Fprintf(stderr, "error: unsupported orig %q (use keyword, greek, or hebrew)\n", *orig)
		return usageExitCode
	}

	var rangeCode int
	switch *rangeName {
	case "all":
		rangeCode = fhl.SearchRangeAll
	case "nt":
		rangeCode = fhl.SearchRangeNT
	case "ot":
		rangeCode = fhl.SearchRangeOT
	default:
		fmt.Fprintf(stderr, "error: unsupported range %q (use all, nt, or ot)\n", *rangeName)
		return usageExitCode
	}
	if (*fromBook == 0) != (*toBook == 0) {
		fmt.Fprintln(stderr, "error: --from-book and --to-book must be used together")
		return usageExitCode
	}
	if *fromBook != 0 {
		if rangeCode != fhl.SearchRangeAll {
			fmt.Fprintln(stderr, "error: --range conflicts with --from-book/--to-book")
			return usageExitCode
		}
		rangeCode = fhl.SearchRangeBooks
	}

	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	aggregateOptions, err := aggregate.options(set)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}
	effectiveLimit := *limit
	if aggregateOptions.Mode() != fhl.AggregateNone {
		effectiveLimit = 0
	}

	query := fhl.SEQuery{
		Version:    *version,
		Orig:       origCode,
		Query:      *queryText,
		Range:      rangeCode,
		RangeFrom:  *fromBook,
		RangeTo:    *toBook,
		Limit:      effectiveLimit,
		Offset:     *offset,
		Simplified: *simplified,
		CountOnly:  *countOnly,
		IndexOnly:  *indexOnly,
		Aggregate:  aggregateOptions,
	}
	if err := query.Validate(); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}

	logger := deps.Logger
	if logger == nil {
		level := slog.LevelInfo
		if *verbose {
			level = slog.LevelDebug
		}
		logger = slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level}))
	}

	fetcher := deps.SearchFetcher
	if fetcher == nil {
		fetcher = fhl.NewSearchClient(nil)
	}

	reqCtx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	logger.Debug("searching FHL se verses", "query", query.Query, "orig", query.Orig, "version", query.Version)

	response, err := fetcher.FetchSearch(reqCtx, query)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := output.RenderSearch(stdout, *format, query, response); err != nil {
		fmt.Fprintf(stderr, "error: render output: %v\n", err)
		return 1
	}
	return 0
}

func runDict(ctx context.Context, args []string, stdout, stderr io.Writer, deps Dependencies) int {
	fs := flag.NewFlagSet("dict", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: fhl-bible-go dict [flags]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Fetch an original-language dictionary entry from the FHL sd.php API.")
		fmt.Fprintln(stderr, "The --sn flag is a Strong's number: G26 = New Testament Greek, H26 = Old Testament Hebrew.")
		fmt.Fprintln(stderr, "The same number exists in both testaments (G26 agape vs H26 Abigail); prefer the G/H prefix.")
		fmt.Fprintln(stderr, "Alternatively --keyword reverse-looks-up entries by keyword (sdict.php; traditional Chinese or English, no --simplified),")
		fmt.Fprintln(stderr, "or --top lists the most frequent original-language words (flash.php; default 200, max 1000).")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}

	sn := fs.String("sn", "", "Strong's number with G/H prefix: G26 (NT Greek) or H26 (OT Hebrew); bare number uses --testament")
	keyword := fs.String("keyword", "", "Reverse-lookup dictionary entries by keyword (mutually exclusive with --sn; no --simplified)")
	limit := fs.Int("limit", 50, "Maximum entries per dictionary section for --keyword (0 = all)")
	top := fs.Int("top", fhl.DefaultDictTop, "List the N most frequent original-language words (1-1000; mutually exclusive with --sn/--keyword)")
	testament := fs.String("testament", "nt", "Testament for bare --sn numbers: nt (Greek) or ot (Hebrew)")
	simplified := fs.Bool("simplified", false, "Use simplified Chinese (default: traditional)")
	format := fs.String("output", output.FormatText, "Output format: text or json")
	timeout := fs.Duration("timeout", 15*time.Second, "Request timeout (e.g. 10s, 1m)")
	verbose := fs.Bool("verbose", false, "Write debug logs to stderr")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return usageExitCode
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "error: dict does not accept positional arguments")
		fs.Usage()
		return usageExitCode
	}
	if *format != output.FormatText && *format != output.FormatJSON {
		fmt.Fprintf(stderr, "error: unsupported output format %q\n", *format)
		return usageExitCode
	}
	if *timeout <= 0 {
		fmt.Fprintln(stderr, "error: timeout must be positive")
		return usageExitCode
	}
	testamentGiven := false
	topGiven := false
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "testament":
			testamentGiven = true
		case "top":
			topGiven = true
		}
	})
	var testamentCode int
	switch strings.ToLower(*testament) {
	case "nt":
		testamentCode = fhl.DictNT
	case "ot":
		testamentCode = fhl.DictOT
	default:
		fmt.Fprintf(stderr, "error: unsupported testament %q (use nt or ot)\n", *testament)
		return usageExitCode
	}
	if topGiven {
		if *sn != "" || *keyword != "" {
			fmt.Fprintln(stderr, "error: --top and --sn/--keyword are mutually exclusive")
			return usageExitCode
		}
		if *simplified {
			fmt.Fprintln(stderr, "error: --simplified is not supported with --top")
			return usageExitCode
		}
		return runDictTop(ctx, *top, testamentCode, *format, *timeout, *verbose, stdout, stderr, deps)
	}
	if *keyword != "" {
		if *sn != "" {
			fmt.Fprintln(stderr, "error: --keyword and --sn are mutually exclusive")
			return usageExitCode
		}
		if *simplified {
			fmt.Fprintln(stderr, "error: --simplified is not supported with --keyword")
			return usageExitCode
		}
		if *limit < 0 || *limit > fhl.MaxLimit {
			fmt.Fprintf(stderr, "error: limit must be between 0 and %d (0 = all)\n", fhl.MaxLimit)
			return usageExitCode
		}
		return runDictKeyword(ctx, *keyword, testamentCode, *limit, *format, *timeout, *verbose, stdout, stderr, deps)
	}
	if *sn == "" {
		fmt.Fprintln(stderr, "error: one of --sn, --keyword, or --top is required")
		fs.Usage()
		return usageExitCode
	}
	refTestament, snNumber, prefixed, err := fhl.ParseStrongRef(*sn)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}
	if prefixed {
		if testamentGiven && testamentCode != refTestament {
			fmt.Fprintf(stderr, "error: --sn %q conflicts with --testament %q\n", *sn, *testament)
			return usageExitCode
		}
		testamentCode = refTestament
	}

	query := fhl.SDQuery{
		Testament:  testamentCode,
		SN:         snNumber,
		Simplified: *simplified,
	}
	if err := query.Validate(); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}

	logger := deps.Logger
	if logger == nil {
		level := slog.LevelInfo
		if *verbose {
			level = slog.LevelDebug
		}
		logger = slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level}))
	}

	fetcher := deps.DictFetcher
	if fetcher == nil {
		fetcher = fhl.NewDictClient(nil)
	}

	reqCtx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	logger.Debug("fetching FHL sd dictionary", "testament", query.Testament, "sn", query.SN)

	response, err := fetcher.FetchDict(reqCtx, query)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := output.RenderDict(stdout, *format, response); err != nil {
		fmt.Fprintf(stderr, "error: render output: %v\n", err)
		return 1
	}
	return 0
}

func runDictKeyword(ctx context.Context, keyword string, testamentCode, limit int, format string, timeout time.Duration, verbose bool, stdout, stderr io.Writer, deps Dependencies) int {
	query := fhl.DictKeywordQuery{Testament: testamentCode, Keyword: keyword}
	if err := query.Validate(); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}
	logger := deps.Logger
	if logger == nil {
		level := slog.LevelInfo
		if verbose {
			level = slog.LevelDebug
		}
		logger = slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level}))
	}
	fetcher := deps.DictKeywordFetcher
	if fetcher == nil {
		fetcher = fhl.NewDictKeywordClient(nil)
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	logger.Debug("fetching FHL sdict keyword lookup", "testament", query.Testament, "keyword", query.Keyword)
	response, err := fetcher.FetchDictKeyword(reqCtx, query)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := output.RenderDictKeyword(stdout, format, response, limit); err != nil {
		fmt.Fprintf(stderr, "error: render output: %v\n", err)
		return 1
	}
	return 0
}

func runDictTop(ctx context.Context, top, testamentCode int, format string, timeout time.Duration, verbose bool, stdout, stderr io.Writer, deps Dependencies) int {
	query := fhl.DictTopQuery{Testament: testamentCode, Top: top}
	if err := query.Validate(); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}
	logger := deps.Logger
	if logger == nil {
		level := slog.LevelInfo
		if verbose {
			level = slog.LevelDebug
		}
		logger = slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level}))
	}
	fetcher := deps.DictTopFetcher
	if fetcher == nil {
		fetcher = fhl.NewDictTopClient(nil)
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	logger.Debug("fetching FHL flash frequency list", "testament", query.Testament, "top", query.Top)
	response, err := fetcher.FetchDictTop(reqCtx, query)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := output.RenderDictTop(stdout, format, response); err != nil {
		fmt.Fprintf(stderr, "error: render output: %v\n", err)
		return 1
	}
	return 0
}

func runBooks(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("books", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: fhl-bible-go books [--output text|json]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "List all 66 Bible book IDs and names.")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}
	format := fs.String("output", output.FormatText, "Output format: text or json")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return usageExitCode
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "error: books does not accept positional arguments")
		fs.Usage()
		return usageExitCode
	}
	if *format != output.FormatText && *format != output.FormatJSON {
		fmt.Fprintf(stderr, "error: unsupported output format %q\n", *format)
		return usageExitCode
	}
	if err := output.RenderBooks(stdout, *format, fhl.AllBooks); err != nil {
		fmt.Fprintf(stderr, "error: render books: %v\n", err)
		return 1
	}
	return 0
}

func runVersions(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("versions", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: fhl-bible-go versions [--category 分類] [--output text|json]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "List Bible translation version codes grouped by category.")
		fmt.Fprintf(stderr, "Categories: %s\n", strings.Join(fhl.VersionCategories(), ", "))
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}
	category := fs.String("category", "", "Only list versions in this category")
	format := fs.String("output", output.FormatText, "Output format: text or json")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return usageExitCode
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "error: versions does not accept positional arguments")
		fs.Usage()
		return usageExitCode
	}
	if *format != output.FormatText && *format != output.FormatJSON {
		fmt.Fprintf(stderr, "error: unsupported output format %q\n", *format)
		return usageExitCode
	}
	versions, ok := fhl.FilterVersions(*category)
	if !ok {
		fmt.Fprintf(stderr, "error: unknown category %q (valid: %s)\n", *category, strings.Join(fhl.VersionCategories(), ", "))
		return usageExitCode
	}
	if err := output.RenderVersions(stdout, *format, versions); err != nil {
		fmt.Fprintf(stderr, "error: render versions: %v\n", err)
		return 1
	}
	return 0
}

func runCalendar(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("calendar", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: fhl-bible-go calendar [--month 月份|--feast 節期|--list] [--output text|json]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Hebrew calendar months and feasts with scripture references (static table, source: FHL MONTH T0003429).")
		fmt.Fprintln(stderr, "Approximate Gregorian months only; no exact date conversion.")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}
	month := fs.String("month", "", "Month by number 1-12, Chinese name/alias （亞筆/尼散/提斯利）, or English name")
	feast := fs.String("feast", "", "Feast by Chinese or English name （逾越節/Passover)")
	list := fs.Bool("list", false, "List all 12 months and 9 feasts")
	format := fs.String("output", output.FormatText, "Output format: text or json")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return usageExitCode
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "error: calendar does not accept positional arguments")
		fs.Usage()
		return usageExitCode
	}
	if *format != output.FormatText && *format != output.FormatJSON {
		fmt.Fprintf(stderr, "error: unsupported output format %q\n", *format)
		return usageExitCode
	}
	modes := 0
	for _, on := range []bool{*month != "", *feast != "", *list} {
		if on {
			modes++
		}
	}
	if modes != 1 {
		fmt.Fprintln(stderr, "error: pick exactly one of --month, --feast, or --list")
		fs.Usage()
		return usageExitCode
	}
	var months []fhl.CalendarMonth
	var feasts []fhl.CalendarFeast
	switch {
	case *list:
		months, feasts = fhl.CalendarMonths, fhl.CalendarFeasts
	case *month != "":
		m, err := fhl.LookupMonth(*month)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return usageExitCode
		}
		months = []fhl.CalendarMonth{m}
	default:
		f, err := fhl.LookupFeast(*feast)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return usageExitCode
		}
		feasts = []fhl.CalendarFeast{f}
	}
	if err := output.RenderCalendar(stdout, *format, months, feasts); err != nil {
		fmt.Fprintf(stderr, "error: render calendar: %v\n", err)
		return 1
	}
	return 0
}

func runMeasure(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("measure", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: fhl-bible-go measure --category <類別> --unit <單位> --value <數值> [--output text|json]")
		fmt.Fprintln(stderr, "       fhl-bible-go measure --list [--output text|json]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Convert biblical weights, measures, and money using the FHL measurement tables")
		fmt.Fprintln(stderr, "(https://bible.fhl.net/new/measurement.html). Offline; no network needed.")
		fmt.Fprintf(stderr, "Categories: %s\n", strings.Join(fhl.MeasureCategoryNames(), ", "))
		fmt.Fprintln(stderr, "Unit accepts the English slug (talent, denarius, cubit, kg) or the Chinese name （他連得、一錢銀子、肘、公斤）.")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}
	category := fs.String("category", "", "Category: "+strings.Join(fhl.MeasureCategoryNames(), ", "))
	unit := fs.String("unit", "", "Unit slug or Chinese name (see --list)")
	value := fs.Float64("value", 0, "Value to convert (must be positive)")
	list := fs.Bool("list", false, "List all categories and units and return")
	format := fs.String("output", output.FormatText, "Output format: text or json")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return usageExitCode
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "error: measure does not accept positional arguments")
		fs.Usage()
		return usageExitCode
	}
	if *format != output.FormatText && *format != output.FormatJSON {
		fmt.Fprintf(stderr, "error: unsupported output format %q\n", *format)
		return usageExitCode
	}
	if *list {
		if *category != "" || *unit != "" || *value != 0 {
			fmt.Fprintln(stderr, "error: --list cannot be combined with --category, --unit, or --value")
			return usageExitCode
		}
		if err := output.RenderMeasureList(stdout, *format, fhl.MeasureCategories()); err != nil {
			fmt.Fprintf(stderr, "error: render measure list: %v\n", err)
			return 1
		}
		return 0
	}
	if *category == "" || *unit == "" {
		fmt.Fprintln(stderr, "error: --category and --unit are required (or use --list)")
		fs.Usage()
		return usageExitCode
	}
	result, err := fhl.ConvertMeasure(*category, *unit, *value)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}
	if err := output.RenderMeasure(stdout, *format, result); err != nil {
		fmt.Fprintf(stderr, "error: render measure: %v\n", err)
		return 1
	}
	return 0
}

func printVerseUsage(w io.Writer, fs *flag.FlagSet) {
	fmt.Fprintln(w, "Usage: fhl-bible-go verse [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Fetch Bible verses from the FHL qb.php JSON API.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags:")
	fs.PrintDefaults()
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Available --version codes:")
	for _, v := range fhl.KnownVersions {
		fmt.Fprintf(w, "  %-12s %s\n", v.Code, v.Name)
	}
}

func runCommentarySearch(ctx context.Context, args []string, stdout, stderr io.Writer, deps Dependencies) int {
	fs := flag.NewFlagSet("commentary-search", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: fhl-bible-go commentary-search [flags]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Search commentary text by keyword via the FHL ssc.php API.")
		fmt.Fprintln(stderr, "Results list where the keyword appears; use the commentary command to fetch the full text.")
		fmt.Fprintln(stderr, "By default only source 3 (信望愛站註釋) is searched; use --source to pick other commentary sources (see commentary --list-sources).")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}

	queryText := fs.String("query", "", "Keyword to search in commentary text (required)")
	source := fs.String("source", strconv.Itoa(fhl.DefaultCommentarySearchSource),
		"Commentary source IDs, comma-separated (default 3 = 信望愛站註釋)")
	limit := fs.Int("limit", 50, "Maximum records to show, 0-500 (0 = all matches)")
	offset := fs.Int("offset", 0, "Records to skip")
	simplified := fs.Bool("simplified", false, "Use simplified Chinese (default: traditional)")
	format := fs.String("output", output.FormatText, "Output format: text or json")
	timeout := fs.Duration("timeout", 15*time.Second, "Request timeout (e.g. 10s, 1m)")
	verbose := fs.Bool("verbose", false, "Write debug logs to stderr")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return usageExitCode
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "error: commentary-search does not accept positional arguments")
		fs.Usage()
		return usageExitCode
	}
	if *format != output.FormatText && *format != output.FormatJSON {
		fmt.Fprintf(stderr, "error: unsupported output format %q\n", *format)
		return usageExitCode
	}
	if *timeout <= 0 {
		fmt.Fprintln(stderr, "error: timeout must be positive")
		return usageExitCode
	}
	if *limit < 0 || *limit > 500 {
		fmt.Fprintln(stderr, "error: --limit must be between 0 and 500 (0 = all matches)")
		return usageExitCode
	}
	if *offset < 0 || *offset > fhl.MaxOffset {
		fmt.Fprintf(stderr, "error: --offset must be between 0 and %d\n", fhl.MaxOffset)
		return usageExitCode
	}

	sources, err := parseSourceIDs(*source)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}
	query := fhl.SSCQuery{
		Sources:    sources,
		Query:      *queryText,
		Simplified: *simplified,
	}
	if err := query.Validate(); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}

	logger := deps.Logger
	if logger == nil {
		level := slog.LevelInfo
		if *verbose {
			level = slog.LevelDebug
		}
		logger = slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level}))
	}

	fetcher := deps.CommentarySearchFetcher
	if fetcher == nil {
		fetcher = fhl.NewCommentarySearchClient(nil)
	}

	reqCtx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	logger.Debug("searching FHL ssc commentary", "query", query.Query, "sources", query.Sources)

	response, err := fetcher.FetchCommentarySearch(reqCtx, query)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	page := output.NewCommentarySearchPage(response, *limit, *offset)
	if err := output.RenderCommentarySearch(stdout, *format, page); err != nil {
		fmt.Fprintf(stderr, "error: render output: %v\n", err)
		return 1
	}
	return 0
}

func runTopic(ctx context.Context, args []string, stdout, stderr io.Writer, deps Dependencies) int {
	fs := flag.NewFlagSet("topic", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: fhl-bible-go topic [flags]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Look up topical Bible study entries via the FHL st.php API (Torrey/Nave).")
		fmt.Fprintln(stderr, "Pick exactly one mode: --query (keyword substring match), --id (numeric topic ID), or --list (browse the topic index).")
		fmt.Fprintln(stderr, "By default only torrey-zh (Torrey 中譯) is searched; use --book all to search all four books (torrey-en, naves-en, torrey-zh, naves-zh).")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}

	queryText := fs.String("query", "", "Keyword matched against topic names (substring)")
	book := fs.String("book", "torrey-zh", "Topic book: torrey-en, naves-en, torrey-zh, naves-zh, or all (all four books)")
	id := fs.Int("id", 0, "Numeric topic ID (e.g. 191 for 信心 in torrey-zh)")
	list := fs.Bool("list", false, "List the topic index of the selected book (default: all entries)")
	limit := fs.Int("limit", 0, "Maximum records to show, 0-500 (default 10, or all with --list; 0 = all matches)")
	offset := fs.Int("offset", 0, "Records to skip")
	indexOnly := fs.Bool("index-only", false, "List id/topic/book only, without outline text")
	countOnly := fs.Bool("count-only", false, "Print only the total match count")
	simplified := fs.Bool("simplified", false, "Use simplified Chinese (default: traditional)")
	format := fs.String("output", output.FormatText, "Output format: text or json")
	timeout := fs.Duration("timeout", 15*time.Second, "Request timeout (e.g. 10s, 1m)")
	verbose := fs.Bool("verbose", false, "Write debug logs to stderr")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return usageExitCode
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "error: topic does not accept positional arguments")
		fs.Usage()
		return usageExitCode
	}
	if *format != output.FormatText && *format != output.FormatJSON {
		fmt.Fprintf(stderr, "error: unsupported output format %q\n", *format)
		return usageExitCode
	}
	if *timeout <= 0 {
		fmt.Fprintln(stderr, "error: timeout must be positive")
		return usageExitCode
	}
	if *limit < 0 || *limit > fhl.MaxLimit {
		fmt.Fprintf(stderr, "error: --limit must be between 0 and %d (0 = all matches; use --offset to page)\n", fhl.MaxLimit)
		return usageExitCode
	}
	if *offset < 0 || *offset > fhl.MaxOffset {
		fmt.Fprintf(stderr, "error: --offset must be between 0 and %d\n", fhl.MaxOffset)
		return usageExitCode
	}
	bookID, ok := fhl.ParseTopicBook(*book)
	if !ok {
		fmt.Fprintf(stderr, "error: unknown --book %q (use torrey-en, naves-en, torrey-zh, naves-zh, or all)\n", *book)
		return usageExitCode
	}
	// Default limit: 10 for keyword/id results (outline text is long),
	// all entries for --list (topic names only). An explicit --limit wins.
	effectiveLimit := *limit
	limitSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "limit" {
			limitSet = true
		}
	})
	if !limitSet && !*list {
		effectiveLimit = 10
	}

	query := fhl.STQuery{
		Book:       bookID,
		ID:         *id,
		Keyword:    *queryText,
		List:       *list,
		CountOnly:  *countOnly,
		Simplified: *simplified,
	}
	if err := query.Validate(); err != nil {
		fmt.Fprintf(stderr, "error: %v (pick exactly one of --query, --id, --list)\n", err)
		return usageExitCode
	}

	logger := deps.Logger
	if logger == nil {
		level := slog.LevelInfo
		if *verbose {
			level = slog.LevelDebug
		}
		logger = slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level}))
	}

	fetcher := deps.TopicFetcher
	if fetcher == nil {
		fetcher = fhl.NewTopicClient(nil)
	}

	reqCtx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	logger.Debug("querying FHL st topics", "book", *book, "keyword", query.Keyword, "id", query.ID, "list", query.List)

	response, err := fetcher.FetchTopic(reqCtx, query)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	page := output.NewTopicPage(response, query, effectiveLimit, *offset, *indexOnly)
	if err := output.RenderTopic(stdout, *format, page, *indexOnly, *countOnly); err != nil {
		fmt.Fprintf(stderr, "error: render output: %v\n", err)
		return 1
	}
	return 0
}

func runApocrypha(ctx context.Context, args []string, stdout, stderr io.Writer, deps Dependencies) int {
	fs := flag.NewFlagSet("apocrypha", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: fhl-bible-go apocrypha [flags]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Read or search apocrypha （次經） verses via the FHL qsub.php/sesub.php APIs.")
		fmt.Fprintln(stderr, "Pick exactly one mode: --list-books (the 15 books), --book with --chapter (read; --verse 1 or 1-5, omit for the whole chapter), or --query (keyword search).")
		fmt.Fprintln(stderr, "Book names accept the Chinese abbreviation, full Chinese name, or English abbreviation (e.g. 馬一, 瑪喀比傳上卷, or 1Mc); run --list-books for all 15.")
		fmt.Fprintln(stderr, "Versions: c1933 (default) or chdc (HTML markup in the text is stripped). --simplified only works with --query: qsub.php misparses the book name when simplified output is requested.")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}

	listBooks := fs.Bool("list-books", false, "List the 15 apocrypha books and exit")
	bookName := fs.String("book", "", "Apocrypha book: Chinese abbreviation, full name, or English abbreviation (e.g. 馬一, 瑪喀比傳上卷, 1Mc)")
	chapter := fs.Int("chapter", 0, "Chapter number (required with --book)")
	verse := fs.String("verse", "", "Verse or range: 1 or 1-5 (omit for whole chapter)")
	queryText := fs.String("query", "", "Keyword to search in apocrypha verses")
	fromBook := fs.String("from-book", "", "First book of the search range (must be used with --to-book; same names as --book)")
	toBook := fs.String("to-book", "", "Last book of the search range (must be used with --from-book; same names as --book)")
	limit := fs.Int("limit", 50, "Maximum search records to return (0 = no limit parameter, API returns all matches)")
	offset := fs.Int("offset", 0, "Search records to skip")
	indexOnly := fs.Bool("index-only", false, "Print only verse references, without verse text (search only)")
	countOnly := fs.Bool("count-only", false, "Print only the total number of matches (search only)")
	aggregate := addAggregateFlags(fs)
	simplified := fs.Bool("simplified", false, "Use simplified Chinese (search only; default: traditional)")
	version := fs.String("version", fhl.ApocryphaVersionDefault, "Apocrypha translation: c1933 or chdc")
	format := fs.String("output", output.FormatText, "Output format: text or json")
	timeout := fs.Duration("timeout", 15*time.Second, "Request timeout (e.g. 10s, 1m)")
	verbose := fs.Bool("verbose", false, "Write debug logs to stderr")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return usageExitCode
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "error: apocrypha does not accept positional arguments")
		fs.Usage()
		return usageExitCode
	}
	if *format != output.FormatText && *format != output.FormatJSON {
		fmt.Fprintf(stderr, "error: unsupported output format %q\n", *format)
		return usageExitCode
	}
	if *timeout <= 0 {
		fmt.Fprintln(stderr, "error: timeout must be positive")
		return usageExitCode
	}
	if *version != fhl.ApocryphaVersionDefault && *version != fhl.ApocryphaVersionCHDC {
		fmt.Fprintf(stderr, "error: unsupported --version %q (use c1933 or chdc)\n", *version)
		return usageExitCode
	}

	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })

	modes := 0
	for _, on := range []bool{*listBooks, *bookName != "", *queryText != ""} {
		if on {
			modes++
		}
	}
	if modes != 1 {
		fmt.Fprintln(stderr, "error: pick exactly one mode: --list-books, --book (read), or --query (search)")
		return usageExitCode
	}
	// Reject flags that belong to another mode instead of silently
	// ignoring them.
	readFlags := []string{"book", "chapter", "verse"}
	searchFlags := []string{"query", "from-book", "to-book", "limit", "offset", "index-only", "count-only", "simplified", "count-by-book", "count-by-chapter", "top-books", "top-chapters"}
	var stray []string
	switch {
	case *listBooks:
		stray = append(readFlags, searchFlags...)
	case *bookName != "":
		stray = searchFlags
	default: // search
		stray = readFlags
	}
	boolValues := map[string]bool{
		"index-only": *indexOnly, "count-only": *countOnly, "simplified": *simplified,
		"count-by-book": *aggregate.countByBook, "count-by-chapter": *aggregate.countByChapter,
	}
	for _, name := range stray {
		if value, isBool := boolValues[name]; isBool && !value {
			continue // an explicit --flag=false is not a mode conflict
		}
		if set[name] {
			if name == "simplified" && *bookName != "" {
				fmt.Fprintln(stderr, "error: --simplified is not supported when reading (--book): qsub.php misparses the book name with simplified output; use it with --query instead")
			} else {
				fmt.Fprintf(stderr, "error: --%s cannot be combined with this mode\n", name)
			}
			return usageExitCode
		}
	}

	logger := deps.Logger
	if logger == nil {
		level := slog.LevelInfo
		if *verbose {
			level = slog.LevelDebug
		}
		logger = slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level}))
	}

	if *listBooks {
		if err := output.RenderApocryphaBooks(stdout, *format, fhl.ApocryphaBooks); err != nil {
			fmt.Fprintf(stderr, "error: render output: %v\n", err)
			return 1
		}
		return 0
	}

	fetcher := deps.ApocryphaFetcher
	if fetcher == nil {
		fetcher = fhl.NewApocryphaClient(nil)
	}
	reqCtx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	if *bookName != "" {
		book, ok := fhl.ParseApocryphaBook(*bookName)
		if !ok {
			fmt.Fprintf(stderr, "error: unknown apocrypha book %q (run \"fhl-bible-go apocrypha --list-books\" to see valid names)\n", *bookName)
			return usageExitCode
		}
		query := fhl.QSubQuery{
			BookID:  book.ID,
			Chapter: *chapter,
			Verse:   *verse,
			Version: *version,
		}
		if err := query.Validate(); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return usageExitCode
		}
		logger.Debug("fetching FHL qsub apocrypha verses",
			"book", book.Chinese, "chapter", query.Chapter, "verse", query.Verse, "version", query.Version)
		response, err := fetcher.FetchApocrypha(reqCtx, query)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		if err := output.RenderApocrypha(stdout, *format, response); err != nil {
			fmt.Fprintf(stderr, "error: render output: %v\n", err)
			return 1
		}
		return 0
	}

	// Search mode.
	if (*fromBook == "") != (*toBook == "") {
		fmt.Fprintln(stderr, "error: --from-book and --to-book must be used together")
		return usageExitCode
	}
	aggregateOptions, err := aggregate.options(set)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}
	effectiveLimit := *limit
	if *countOnly && !set["limit"] {
		// sesub.php caps record_count at limit even with count_only, so
		// an unqualified --count-only must not send the default limit
		// or it would report 50 instead of the total.
		effectiveLimit = 0
	}
	if aggregateOptions.Mode() != fhl.AggregateNone {
		effectiveLimit = 0
	}
	query := fhl.SESubQuery{
		Version:    *version,
		Query:      *queryText,
		Limit:      effectiveLimit,
		Offset:     *offset,
		CountOnly:  *countOnly,
		IndexOnly:  *indexOnly,
		Simplified: *simplified,
		Aggregate:  aggregateOptions,
	}
	if *fromBook != "" {
		from, ok := fhl.ParseApocryphaBook(*fromBook)
		if !ok {
			fmt.Fprintf(stderr, "error: unknown apocrypha book %q for --from-book (run \"fhl-bible-go apocrypha --list-books\" to see valid names)\n", *fromBook)
			return usageExitCode
		}
		to, ok := fhl.ParseApocryphaBook(*toBook)
		if !ok {
			fmt.Fprintf(stderr, "error: unknown apocrypha book %q for --to-book (run \"fhl-bible-go apocrypha --list-books\" to see valid names)\n", *toBook)
			return usageExitCode
		}
		query.RangeFrom = from.ID
		query.RangeTo = to.ID
	}
	if err := query.Validate(); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}
	logger.Debug("searching FHL sesub apocrypha verses",
		"query", query.Query, "version", query.Version,
		"range_from", query.RangeFrom, "range_to", query.RangeTo)
	response, err := fetcher.FetchApocryphaSearch(reqCtx, query)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := output.RenderApocryphaSearch(stdout, *format, query, response); err != nil {
		fmt.Fprintf(stderr, "error: render output: %v\n", err)
		return 1
	}
	return 0
}

func runApostolicFathers(ctx context.Context, args []string, stdout, stderr io.Writer, deps Dependencies) int {
	fs := flag.NewFlagSet("apostolic-fathers", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: fhl-bible-go apostolic-fathers [flags]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Read or search Apostolic Fathers （使徒教父著作） via the FHL qaf.php/seaf.php APIs.")
		fmt.Fprintln(stderr, "Pick exactly one mode: --list-books (the 17 works), --book with --chapter (read; --verse 1 or 1-5, omit for the whole chapter), or --query (keyword search).")
		fmt.Fprintln(stderr, "Book names accept the full Chinese name or English abbreviation (e.g. 革利免一書 or \"1 Clem.\"); run --list-books for all 17. The translation is fixed （黃錫木主編《使徒教父著作》).")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}

	listBooks := fs.Bool("list-books", false, "List the 17 Apostolic Fathers works and exit")
	bookName := fs.String("book", "", "Work: full Chinese name or English abbreviation (e.g. 革利免一書, \"1 Clem.\")")
	chapter := fs.Int("chapter", 0, "Chapter number (required with --book)")
	verse := fs.String("verse", "", "Verse or range: 1 or 1-5 (omit for whole chapter)")
	queryText := fs.String("query", "", "Keyword to search in Apostolic Fathers text")
	fromBook := fs.String("from-book", "", "First work of the search range (must be used with --to-book; same names as --book)")
	toBook := fs.String("to-book", "", "Last work of the search range (must be used with --from-book; same names as --book)")
	limit := fs.Int("limit", 50, "Maximum search records to return (0 = no limit parameter, API returns all matches)")
	offset := fs.Int("offset", 0, "Search records to skip")
	indexOnly := fs.Bool("index-only", false, "Print only references, without text (search only)")
	countOnly := fs.Bool("count-only", false, "Print only the total number of matches (search only)")
	aggregate := addAggregateFlags(fs)
	simplified := fs.Bool("simplified", false, "Use simplified Chinese (default: traditional)")
	format := fs.String("output", output.FormatText, "Output format: text or json")
	timeout := fs.Duration("timeout", 15*time.Second, "Request timeout (e.g. 10s, 1m)")
	verbose := fs.Bool("verbose", false, "Write debug logs to stderr")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return usageExitCode
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "error: apostolic-fathers does not accept positional arguments")
		fs.Usage()
		return usageExitCode
	}
	if *format != output.FormatText && *format != output.FormatJSON {
		fmt.Fprintf(stderr, "error: unsupported output format %q\n", *format)
		return usageExitCode
	}
	if *timeout <= 0 {
		fmt.Fprintln(stderr, "error: timeout must be positive")
		return usageExitCode
	}

	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })

	modes := 0
	for _, on := range []bool{*listBooks, *bookName != "", *queryText != ""} {
		if on {
			modes++
		}
	}
	if modes != 1 {
		fmt.Fprintln(stderr, "error: pick exactly one mode: --list-books, --book (read), or --query (search)")
		return usageExitCode
	}
	readFlags := []string{"book", "chapter", "verse"}
	searchFlags := []string{"query", "from-book", "to-book", "limit", "offset", "index-only", "count-only", "count-by-book", "count-by-chapter", "top-books", "top-chapters"}
	var stray []string
	switch {
	case *listBooks:
		stray = append(append([]string{}, readFlags...), searchFlags...)
		if *simplified {
			stray = append(stray, "simplified")
		}
	case *bookName != "":
		stray = searchFlags
	default:
		stray = readFlags
	}
	boolValues := map[string]bool{
		"index-only": *indexOnly, "count-only": *countOnly, "simplified": *simplified,
		"count-by-book": *aggregate.countByBook, "count-by-chapter": *aggregate.countByChapter,
	}
	for _, name := range stray {
		if value, isBool := boolValues[name]; isBool && !value {
			continue
		}
		if set[name] {
			fmt.Fprintf(stderr, "error: --%s cannot be combined with this mode\n", name)
			return usageExitCode
		}
	}

	logger := deps.Logger
	if logger == nil {
		level := slog.LevelInfo
		if *verbose {
			level = slog.LevelDebug
		}
		logger = slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level}))
	}

	if *listBooks {
		if err := output.RenderApostolicFathersBooks(stdout, *format, fhl.ApostolicFathersBooks); err != nil {
			fmt.Fprintf(stderr, "error: render output: %v\n", err)
			return 1
		}
		return 0
	}

	fetcher := deps.ApostolicFathersFetcher
	if fetcher == nil {
		fetcher = fhl.NewApostolicFathersClient(nil)
	}
	reqCtx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	if *bookName != "" {
		book, ok := fhl.ParseApostolicFathersBook(*bookName)
		if !ok {
			fmt.Fprintf(stderr, "error: unknown apostolic-fathers book %q (run \"fhl-bible-go apostolic-fathers --list-books\" to see valid names)\n", *bookName)
			return usageExitCode
		}
		query := fhl.QAFQuery{
			BookID:     book.ID,
			Chapter:    *chapter,
			Verse:      *verse,
			Simplified: *simplified,
		}
		if err := query.Validate(); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return usageExitCode
		}
		logger.Debug("fetching FHL qaf apostolic fathers verses",
			"book", book.Name, "chapter", query.Chapter, "verse", query.Verse)
		response, err := fetcher.FetchApostolicFathers(reqCtx, query)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		if err := output.RenderApostolicFathers(stdout, *format, response); err != nil {
			fmt.Fprintf(stderr, "error: render output: %v\n", err)
			return 1
		}
		return 0
	}

	if (*fromBook == "") != (*toBook == "") {
		fmt.Fprintln(stderr, "error: --from-book and --to-book must be used together")
		return usageExitCode
	}
	aggregateOptions, err := aggregate.options(set)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}
	effectiveLimit := *limit
	if *countOnly && !set["limit"] {
		effectiveLimit = 0
	}
	if aggregateOptions.Mode() != fhl.AggregateNone {
		effectiveLimit = 0
	}
	query := fhl.SEAFQuery{
		Query:      *queryText,
		Limit:      effectiveLimit,
		Offset:     *offset,
		CountOnly:  *countOnly,
		IndexOnly:  *indexOnly,
		Simplified: *simplified,
		Aggregate:  aggregateOptions,
	}
	if *fromBook != "" {
		from, ok := fhl.ParseApostolicFathersBook(*fromBook)
		if !ok {
			fmt.Fprintf(stderr, "error: unknown apostolic-fathers book %q for --from-book (run \"fhl-bible-go apostolic-fathers --list-books\" to see valid names)\n", *fromBook)
			return usageExitCode
		}
		to, ok := fhl.ParseApostolicFathersBook(*toBook)
		if !ok {
			fmt.Fprintf(stderr, "error: unknown apostolic-fathers book %q for --to-book (run \"fhl-bible-go apostolic-fathers --list-books\" to see valid names)\n", *toBook)
			return usageExitCode
		}
		query.RangeFrom = from.ID
		query.RangeTo = to.ID
	}
	if err := query.Validate(); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}
	logger.Debug("searching FHL seaf apostolic fathers verses",
		"query", query.Query, "range_from", query.RangeFrom, "range_to", query.RangeTo)
	response, err := fetcher.FetchApostolicFathersSearch(reqCtx, query)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := output.RenderApostolicFathersSearch(stdout, *format, query, response); err != nil {
		fmt.Fprintf(stderr, "error: render output: %v\n", err)
		return 1
	}
	return 0
}

func runPlaces(ctx context.Context, args []string, stdout, stderr io.Writer, deps Dependencies) int {
	fs := flag.NewFlagSet("places", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: fhl-bible-go places [flags]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "List places and objects mentioned in a verse via the FHL sobj.php API.")
		fmt.Fprintln(stderr, "The --book flag accepts a book ID 1-66, Chinese abbreviation, English name, or FHL abbreviation (e.g. 8, 得, or Ruth; run the books command for IDs).")
		fmt.Fprintln(stderr, "Omit --verse for the whole chapter. Text output shows the first coordinate; JSON keeps the full objpath.")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}

	bookName := fs.String("book", "", "Bible book: ID 1-66, Chinese abbreviation, English name, or FHL abbreviation (e.g. 8, 得, Ruth; required)")
	chapter := fs.Int("chapter", 0, "Chapter number (required)")
	verse := fs.String("verse", "", "Verse expression: 2, 1-3, or 1,2 (omit for whole chapter)")
	sitesOnly := fs.Bool("sites-only", false, "Only list places (is_site=1), hiding objects")
	detail := fs.String("detail", "", "Fetch one place's detail page as markdown, selected by id or name from this result (e.g. 2 or 伯利恆)")
	format := fs.String("output", output.FormatText, "Output format: text or json")
	timeout := fs.Duration("timeout", 15*time.Second, "Request timeout (e.g. 10s, 1m)")
	verbose := fs.Bool("verbose", false, "Write debug logs to stderr")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return usageExitCode
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "error: places does not accept positional arguments")
		fs.Usage()
		return usageExitCode
	}
	if *format != output.FormatText && *format != output.FormatJSON {
		fmt.Fprintf(stderr, "error: unsupported output format %q\n", *format)
		return usageExitCode
	}
	if *timeout <= 0 {
		fmt.Fprintln(stderr, "error: timeout must be positive")
		return usageExitCode
	}
	book, ok := fhl.ParseBook(*bookName)
	if !ok {
		fmt.Fprintf(stderr, "error: unknown book %q (use an ID 1-66, Chinese abbreviation, English name, or FHL abbreviation; run \"fhl-bible-go books\" to see valid books)\n", *bookName)
		return usageExitCode
	}

	query := fhl.SObjQuery{
		Book:    book.ID,
		Chapter: *chapter,
		Verse:   *verse,
	}
	if err := query.Validate(); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return usageExitCode
	}

	logger := deps.Logger
	if logger == nil {
		level := slog.LevelInfo
		if *verbose {
			level = slog.LevelDebug
		}
		logger = slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level}))
	}

	fetcher := deps.PlacesFetcher
	if fetcher == nil {
		fetcher = fhl.NewPlacesClient(nil)
	}

	reqCtx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	logger.Debug("fetching FHL sobj places",
		"book", book.Engs, "chapter", query.Chapter, "verse", query.Verse, "sites_only", *sitesOnly)

	response, err := fetcher.FetchPlaces(reqCtx, query)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if *detail != "" {
		rec, err := fhl.MatchPlaceDetail(response.Records, *detail)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return usageExitCode
		}
		df, ok := fetcher.(fhl.PlaceDetailFetcher)
		if !ok {
			df = fhl.NewPlacesClient(nil)
		}
		d, err := df.FetchPlaceDetail(reqCtx, int(rec.ID))
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		if err := output.RenderPlaceDetail(stdout, *format, d); err != nil {
			fmt.Fprintf(stderr, "error: render output: %v\n", err)
			return 1
		}
		return 0
	}
	if err := output.RenderPlaces(stdout, *format, response, *sitesOnly); err != nil {
		fmt.Fprintf(stderr, "error: render output: %v\n", err)
		return 1
	}
	return 0
}

func runMCP(ctx context.Context, args []string, stdout, stderr io.Writer, deps Dependencies) int {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: fhl-bible-go mcp [flags]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Start an MCP (Model Context Protocol) server.")
		fmt.Fprintln(stderr, "  stdio  — reads JSON-RPC from stdin, writes to stdout (default)")
		fmt.Fprintln(stderr, "  http   — Streamable HTTP (stateless, protocol 2025-03-26); POST /mcp")
		fmt.Fprintln(stderr, "  sse    — legacy HTTP+SSE (protocol 2024-11-05); GET /sse + POST /message")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Environment variables (flags take precedence):")
		fmt.Fprintln(stderr, "  FHL_MCP_PROTOCOL  stdio|http|sse")
		fmt.Fprintln(stderr, "  FHL_MCP_HOST      listen host (http/sse only)")
		fmt.Fprintln(stderr, "  FHL_MCP_PORT      listen port (http/sse only)")
		fmt.Fprintln(stderr, "  FHL_MCP_TIMEOUT   per-request timeout (e.g. 15s)")
		fmt.Fprintln(stderr, "  FHL_MCP_VERBOSE   true|false")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}
	protocol := fs.String("protocol", envStr("FHL_MCP_PROTOCOL", "stdio"), "Transport: stdio or http")
	host := fs.String("host", envStr("FHL_MCP_HOST", "127.0.0.1"), "Listen host for http transport (env: FHL_MCP_HOST); pass 0.0.0.0 explicitly to expose beyond loopback")
	port := fs.String("port", envStr("FHL_MCP_PORT", "10000"), "Listen port for http transport (env: FHL_MCP_PORT)")
	timeout := fs.Duration("timeout", envDuration("FHL_MCP_TIMEOUT", 15*time.Second), "Per-request timeout (env: FHL_MCP_TIMEOUT)")
	verbose := fs.Bool("verbose", envBool("FHL_MCP_VERBOSE", false), "Debug logs to stderr (env: FHL_MCP_VERBOSE)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return usageExitCode
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "error: mcp does not accept positional arguments")
		fs.Usage()
		return usageExitCode
	}

	level := slog.LevelInfo
	if *verbose {
		level = slog.LevelDebug
	}
	logger := deps.Logger
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level}))
	}

	mcpDeps := mcp.Dependencies{
		Fetcher:                 deps.Fetcher,
		CommentaryFetcher:       deps.CommentaryFetcher,
		WordAnalysisFetcher:     deps.WordAnalysisFetcher,
		SearchFetcher:           deps.SearchFetcher,
		DictFetcher:             deps.DictFetcher,
		DictKeywordFetcher:      deps.DictKeywordFetcher,
		DictTopFetcher:          deps.DictTopFetcher,
		CommentarySearchFetcher: deps.CommentarySearchFetcher,
		TopicFetcher:            deps.TopicFetcher,
		ReferenceFetcher:        deps.ReferenceFetcher,
		ApocryphaFetcher:        deps.ApocryphaFetcher,
		ApostolicFathersFetcher: deps.ApostolicFathersFetcher,
		PlacesFetcher:           deps.PlacesFetcher,
		Timeout:                 *timeout,
	}
	server := mcp.NewServer(mcpDeps, logger)

	switch strings.ToLower(*protocol) {
	case "stdio":
		stdin := deps.Stdin
		if stdin == nil {
			stdin = os.Stdin
		}
		if err := server.Serve(ctx, stdin, stdout); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return 0
			}
			fmt.Fprintf(stderr, "error: mcp server: %v\n", err)
			return 1
		}
	case "http":
		addr := net.JoinHostPort(*host, *port)
		if err := server.ServeStreamableHTTP(ctx, addr); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return 0
			}
			fmt.Fprintf(stderr, "error: mcp http server: %v\n", err)
			return 1
		}
	case "sse":
		addr := net.JoinHostPort(*host, *port)
		if err := server.ServeHTTP(ctx, addr); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return 0
			}
			fmt.Fprintf(stderr, "error: mcp sse server: %v\n", err)
			return 1
		}
	default:
		fmt.Fprintf(stderr, "error: unsupported protocol %q (use stdio, http, or sse)\n", *protocol)
		return usageExitCode
	}
	return 0
}

// envStr returns the value of the named environment variable, or def if unset/empty.
func envStr(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

// envBool parses a boolean environment variable; returns def on parse error or if unset.
func envBool(name string, def bool) bool {
	v := os.Getenv(name)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}

// envDuration parses a duration environment variable; returns def on parse error or if unset.
func envDuration(name string, def time.Duration) time.Duration {
	v := os.Getenv(name)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return def
	}
	return d
}
