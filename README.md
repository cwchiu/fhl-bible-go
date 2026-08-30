# fhl-bible-go

A modern Go 1.27 CLI for retrieving Bible verses and commentaries from the [FHL Bible JSON API](https://bible.fhl.net/json/). Standard library only, single binary, no runtime dependencies.

## Install

```powershell
go build -o fhl-bible-go.exe .\cmd\fhl-bible-go
```

## Commands

### `verse` — fetch Bible verses

```powershell
# Genesis 1:1 in traditional Chinese (default)
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1

# Whole chapter
.\fhl-bible-go.exe verse --book 43 --chapter 3

# Verse range
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1-5

# Different translation
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1 --version unv

# Original language (Hebrew OT / Greek NT)
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1 --version org

# Machine-readable JSON output
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1 --output json

# Simplified Chinese
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1 --simplified

# With Strong's numbers, shorter timeout, and debug logs
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1 --strong --timeout 5s --verbose
```

| Flag | Default | Description |
|---|---|---|
| `--book` | required | Bible book ID (1–66). 1=Genesis, 66=Revelation. |
| `--chapter` | required | Chapter number. |
| `--verse` | (whole chapter) | Verse expression: `1`, `1-5`, `1,5,6`, `1-2,5,8-3`. |
| `--version` | `nstrunv` | FHL translation code. Run `--help` for a full list. |
| `--strong` | false | Include Strong's numbers. |
| `--simplified` | false | Simplified Chinese (`gb=1`); default is traditional. |
| `--output` | `text` | `text` for human-readable or `json` for machine-readable. |
| `--timeout` | `15s` | Whole-request deadline. |
| `--verbose` | false | Write debug logs to stderr. |

Available `--version` codes (run `verse --help` to see the full list):

| Code | Translation |
|---|---|
| `unv` | 和合本 |
| `rcuv` | 和合本 2010 |
| `tcv2019` | 現代中文譯本 2019 |
| `ncv` | 新譯本 |
| `org` | 原文 (BHS Hebrew / UBS6 Greek) |
| `esv` | ESV |
| `kjv` | KJV |

### `books` — list all 66 book IDs and names

```powershell
# Text table
.\fhl-bible-go.exe books

# JSON array
.\fhl-bible-go.exe books --output json
```

| Flag | Default | Description |
|---|---|---|
| `--output` | `text` | `text` or `json` |

### `commentary` — fetch verse commentary

```powershell
# Commentary for Genesis 1:10
.\fhl-bible-go.exe commentary --book 1 --chapter 1 --verse 10

# Whole-chapter section (verse 0)
.\fhl-bible-go.exe commentary --book 1 --chapter 1

# JSON output
.\fhl-bible-go.exe commentary --book 1 --chapter 1 --verse 10 --output json
```

| Flag | Default | Description |
|---|---|---|
| `--book` | required | Bible book ID (1–66). Use `books` command for IDs. |
| `--chapter` | required | Chapter number. |
| `--verse` | `0` | Verse number (`0` = whole chapter section). |
| `--simplified` | false | Simplified Chinese. |
| `--output` | `text` | `text` or `json`. |
| `--timeout` | `15s` | Whole-request deadline. |
| `--verbose` | false | Debug logs to stderr. |

### `words` — fetch word analysis (字彙分析)

Fetch original-language word analysis from the FHL `qp.php` API. Each word in the verse shows its Strong's number, grammatical form, root, and Chinese meaning.

> **Note:** Not all 66 books have word analysis data. Books without data return an API error.

```powershell
# Word analysis for Genesis 1:10
.\fhl-bible-go.exe words --book 1 --chapter 1 --verse 10

# JSON output
.\fhl-bible-go.exe words --book 1 --chapter 1 --verse 10 --output json

# Simplified Chinese
.\fhl-bible-go.exe words --book 1 --chapter 1 --verse 10 --simplified
```

| Flag | Default | Description |
|---|---|---|
| `--book` | required | Bible book ID (1–66). |
| `--chapter` | required | Chapter number. |
| `--verse` | required | Verse number (≥1; qp.php requires a specific verse). |
| `--simplified` | false | Simplified Chinese. |
| `--output` | `text` | `text` or `json`. |
| `--timeout` | `15s` | Whole-request deadline. |
| `--verbose` | false | Debug logs to stderr. |

### `mcp` — MCP stdio/http server

Start an [MCP (Model Context Protocol)](https://modelcontextprotocol.io/) server that exposes all four commands (`verse`, `books`, `commentary`, `words`) as MCP tools. Supports two transports:

- **stdio** (default) — reads JSON-RPC 2.0 from stdin, writes responses to stdout; ideal for Claude Desktop / Claude Code
- **http** — HTTP+SSE server; clients connect via `GET /sse` for events and `POST /message?sessionId=<id>` for requests

```powershell
# stdio mode (default)
.\fhl-bible-go.exe mcp

# HTTP+SSE mode
.\fhl-bible-go.exe mcp --protocol http --host 0.0.0.0 --port 10000

# With debug logging
.\fhl-bible-go.exe mcp --protocol http --verbose
```

| Flag | Default | Env var | Description |
|---|---|---|---|
| `--protocol` | `stdio` | `FHL_MCP_PROTOCOL` | Transport: `stdio` or `http` |
| `--host` | `0.0.0.0` | `FHL_MCP_HOST` | Listen host (http only) |
| `--port` | `10000` | `FHL_MCP_PORT` | Listen port (http only) |
| `--timeout` | `15s` | `FHL_MCP_TIMEOUT` | Per-request tool call timeout |
| `--verbose` | `false` | `FHL_MCP_VERBOSE` | Debug logs to stderr (Info level always active) |

Environment variables set defaults; CLI flags override them.

#### Claude Desktop integration (stdio)

Add to your `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "fhl-bible": {
      "command": "fhl-bible-go",
      "args": ["mcp"]
    }
  }
}
```

On Windows, use the full path:

```json
{
  "mcpServers": {
    "fhl-bible": {
      "command": "C:\\path\\to\\fhl-bible-go.exe",
      "args": ["mcp"]
    }
  }
}
```

#### HTTP+SSE integration

```json
{
  "mcpServers": {
    "fhl-bible": {
      "command": "fhl-bible-go",
      "args": ["mcp", "--protocol", "http", "--port", "10000"]
    }
  }
}
```

Or run the server independently and point your client at `http://localhost:10000/sse`.

#### Available MCP tools

| Tool | Description |
|---|---|
| `verse` | Fetch Bible verses. Args: `book` (int), `chapter` (int), `verse`? (string), `version`? (string), `simplified`? (bool), `strong`? (bool) |
| `books` | List all 66 books. No required args. |
| `commentary` | Fetch verse commentary. Args: `book` (int), `chapter` (int), `verse`? (int, default 0), `simplified`? (bool) |
| `words` | Fetch original-language word analysis. Args: `book` (int), `chapter` (int), `verse` (int, required), `simplified`? (bool) |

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
