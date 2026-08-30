package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
	"github.com/cwchiu/fhl-bible-go/internal/output"
)

const usageExitCode = 2

// Dependencies supplies replaceable boundaries for application tests.
type Dependencies struct {
	Fetcher             fhl.Fetcher
	CommentaryFetcher   fhl.CommentaryFetcher
	WordAnalysisFetcher fhl.WordAnalysisFetcher
	Logger              *slog.Logger
}

// Run parses args, executes the requested command, and returns a process exit code.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer, deps Dependencies) int {
	if len(args) == 0 {
		printRootUsage(stderr)
		return usageExitCode
	}
	switch args[0] {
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

func printRootUsage(w io.Writer) {
	fmt.Fprint(w, `Usage:
  fhl-bible-go <command> [flags]

Commands:
  books        List all 66 Bible book IDs and names
  commentary   Fetch commentary for a Bible verse from FHL sc.php
  verse        Fetch Bible verses from the FHL qb.php API
  words        Fetch word analysis for a Bible verse from FHL qp.php

Run "fhl-bible-go <command> --help" for available flags.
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
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}

	book := fs.Int("book", 0, "Bible book ID (1-66, required)")
	chapter := fs.Int("chapter", 0, "Chapter number (required)")
	verse := fs.Int("verse", 0, "Verse number (0 = whole chapter section, default 0)")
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

	query := fhl.SCQuery{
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

	fetcher := deps.CommentaryFetcher
	if fetcher == nil {
		fetcher = fhl.NewCommentaryClient(nil)
	}

	reqCtx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	logger.Debug("fetching FHL sc commentary",
		"book", query.Book, "chapter", query.Chapter, "verse", query.Verse)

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
