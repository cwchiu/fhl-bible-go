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
	Fetcher fhl.Fetcher
	Logger  *slog.Logger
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
  books    List all 66 Bible book IDs and names
  verse    Fetch Bible verses from the FHL qb.php API

Run "fhl-bible-go <command> --help" for available flags.
`)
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
