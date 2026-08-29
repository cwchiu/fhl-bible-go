# fhl-bible-go

A modern Go 1.27 CLI for retrieving Bible verses from the [FHL qb.php JSON API](https://bible.fhl.net/json/). Standard library only, single binary, no runtime dependencies.

## Install

```powershell
go build -o fhl-bible-go.exe .\cmd\fhl-bible-go
```

## Usage

```powershell
# Genesis 1:1 in traditional Chinese (default)
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1

# Whole chapter
.\fhl-bible-go.exe verse --book 43 --chapter 3

# Verse range
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1-5

# Different translation
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1 --version unv

# Machine-readable JSON output
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1 --output json

# Simplified Chinese
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1 --simplified

# With Strong's numbers, shorter timeout, and debug logs
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1 --strong --timeout 5s --verbose
```

## Flags

| Flag | Default | Description |
|---|---|---|
| `--book` | required | Bible book ID (1–66). 1=Genesis, 66=Revelation. |
| `--chapter` | required | Chapter number. |
| `--verse` | (whole chapter) | Verse expression: `1`, `1-5`, `1,5,6`, `1-2,5,8-3`. |
| `--version` | `nstrunv` | FHL translation code. |
| `--strong` | false | Include Strong's numbers. |
| `--simplified` | false | Simplified Chinese (`gb=1`); default is traditional. |
| `--output` | `text` | `text` for human-readable or `json` for machine-readable. |
| `--timeout` | `15s` | Whole-request deadline. |
| `--verbose` | false | Write debug logs to stderr. |

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Success |
| 1 | Network, HTTP, API, decoding, or rendering failure |
| 2 | Invalid flags or usage error |

## Data use

Some FHL Bible translations are licensed for use on the FHL site only. Review the [FHL copyright notice](https://www.fhl.net/main/fhl/fhl8.html) before using returned text. This CLI does not cache, bulk-download, or redistribute Bible content.

## Development

```powershell
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go build ./cmd/fhl-bible-go
```
