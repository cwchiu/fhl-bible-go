# fhl-bible-go

[正體中文](README.md) | English

A modern Go 1.27 CLI for retrieving Bible verses and commentaries from the [FHL Bible JSON API](https://bible.fhl.net/json/). Standard library only, single binary, no runtime dependencies.

## Install

```powershell
go build -o fhl-bible-go.exe .\cmd\fhl-bible-go
```

Precompiled archives are also attached to each
[GitHub Release](https://github.com/cwchiu/fhl-bible-go/releases):

| OS | Architectures | Archive |
|---|---|---|
| Windows | amd64, arm64 | `.zip` |
| Linux | amd64, arm64 | `.tar.gz` |
| macOS | amd64, arm64 | `.tar.gz` |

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

# Reference string via qsb.php (Chinese abbreviation or full English name)
.\fhl-bible-go.exe verse --ref "約 3:16"
.\fhl-bible-go.exe verse --ref "John 3:16-18" --version esv
```

| Flag | Default | Description |
|---|---|---|
| `--book` | required | Bible book ID (1–66). 1=Genesis, 66=Revelation. |
| `--chapter` | required | Chapter number. |
| `--verse` | (whole chapter) | Verse expression: `1`, `1-5`, `1,5,6`, `1-2,5,8-3`. |
| `--detail` | (none) | Fetch one place detail page as markdown, by id or name (e.g. `2` or `伯利恆`). |
| `--ref` | — | Reference string via qsb.php, e.g. `約 3:16`, `John 3:16-18`, `創 1:1;約 3:16`. Cannot combine with `--book`/`--chapter`/`--verse`/`--strong`/`--simplified` (simplified Chinese not supported). Chinese full names (約翰福音) and English abbreviations (Jn) are not supported. The variant character 啓 is normalized to 啟 automatically (e.g. `啓 3:1` works). |
| `--version` | `nstrunv` | FHL translation code (94 versions; run `versions` for the full categorized list). |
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

Multiple commentary sources can be compared in one call (`--source 1,2,3,4`, including cross-references); omitting `--source` returns only the default source `3` (信望愛站註釋), so pass `--source` explicitly for multi-source comparison. `--list-sources` lists all 7 sources.

```powershell
# Commentary for Genesis 1:10
.\fhl-bible-go.exe commentary --book 1 --chapter 1 --verse 10

# Whole-chapter section (verse 0; some chapters have none — then add --verse)
.\fhl-bible-go.exe commentary --book 1 --chapter 1 --verse 0

# JSON output
.\fhl-bible-go.exe commentary --book 1 --chapter 1 --verse 10 --output json

# List valid commentary sources (IDs for --source)
.\fhl-bible-go.exe commentary --list-sources

# Cross-references only (source 4 = 串珠)
.\fhl-bible-go.exe commentary --book 1 --chapter 1 --verse 2 --source 4

# Multi-source comparison (1,2,3,4 incl. cross-references; omitting --source returns default source 3 only)
.\fhl-bible-go.exe commentary --book 1 --chapter 1 --verse 10 --source 1,2,3,4
```

| Flag | Default | Description |
|---|---|---|
| `--book` | required | Bible book ID (1–66). Use `books` command for IDs. |
| `--chapter` | required | Chapter number. |
| `--verse` | `0` | Verse number (`0` = whole chapter section). |
| `--source` | `3` | Commentary source IDs, comma-separated; multiple allowed for comparison (e.g. `1,2,3,4`; `4` = 串珠); omitting returns default source `3` (信望愛站註釋) only. |
| `--list-sources` | false | List all 7 valid commentary sources and exit (cannot combine with other location flags). |
| `--simplified` | false | Simplified Chinese. |
| `--output` | `text` | `text` or `json`. |
| `--timeout` | `15s` | Whole-request deadline. |
| `--verbose` | false | Debug logs to stderr. |

### `commentary-search` — search commentary text （註釋搜尋）

Search commentary content by keyword via the FHL `ssc.php` API. Results list **where** the keyword appears (book/chapter/verse range and commentary source), not the commentary text itself; fetch the full text with the `commentary` command. Text output ends with an example command for the first result.

By default only source `3` （信望愛站註釋） is searched — this is stated explicitly because the API defaults to it silently. Use `--source` to search other commentary sources (see `commentary --list-sources`).

> **Note:** The API returns all matches at once and fails when a keyword matches more than 500 records; use a longer keyword or a specific `--source` then. `--limit`/`--offset` page through results on the client side.

```powershell
# Search 信望愛站註釋 (default source 3) for 恩典
.\fhl-bible-go.exe commentary-search --query 恩典

# Search other sources, second page, JSON output
.\fhl-bible-go.exe commentary-search --query 恩典 --source 3,8 --limit 50 --offset 50 --output json
```

| Flag | Default | Description |
|---|---|---|
| `--query` | required | Keyword to search in commentary text. |
| `--source` | `3` | Commentary source IDs, comma-separated (default `3` = 信望愛站註釋）. |
| `--limit` | `50` | Maximum records to show, 0–500 (`0` = all matches). |
| `--offset` | `0` | Records to skip (0-based). |
| `--simplified` | false | Simplified Chinese. |
| `--output` | `text` | `text` or `json` (JSON: `{total, offset, limit, record}`). |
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

### `search` — search verses by keyword or Strong's number （經文搜尋）

Search Bible verses via the FHL `se.php` API, by keyword or by Greek/Hebrew Strong's number.

> **Pagination contract:** `--limit` defaults to 100; `--limit 0` auto-paginates to return all matches (capped at 20000); `--offset` is 0-based; records are in stable canonical (book/chapter/verse) order, one record per distinct verse, deduplicated. JSON responses carry `record_count` (records in this page), `total_count` (exact total), `offset`, `limit`, `has_more`, and `truncated`; `--count-only` returns the exact total with `count_method: distinct_bible_verse` and `truncated: false`. Totals stay exact for high-frequency terms over 500 matches; a page that may not be the last costs one extra upstream count request.

> **Aggregate modes:** `--count-by-book` / `--count-by-chapter` / `--top-books N` / `--top-chapters N` (mutually exclusive, and not combinable with `--count-only`/`--limit`/`--offset`) return per-book/per-chapter match counts instead of verses (JSON carries `total_count`, `count_method`, and `aggregate.counts` with book ID, engs, Chinese abbreviation and full name per group; sorted by count descending, ties by book order). Use them for ranking questions instead of fetching every matching verse. The `apocrypha` and `apostolic-fathers` searches accept the same flags.

```powershell
# Keyword search (default version unv, limit 100)
.\fhl-bible-go.exe search --query 愛

# New Testament only, JSON output
.\fhl-bible-go.exe search --query 愛 --range nt --output json

# Greek Strong's number search (26 = agape)
.\fhl-bible-go.exe search --query 26 --orig greek

# Hebrew Strong's number within a book range (Genesis–Malachi)
.\fhl-bible-go.exe search --query 157 --orig hebrew --from-book 1 --to-book 39

# Total match count only / references only
.\fhl-bible-go.exe search --query 愛 --count-only
.\fhl-bible-go.exe search --query 愛 --index-only --limit 0

# Aggregate ranking: which book mentions 神 most (no verse text fetched)
.\fhl-bible-go.exe search --query 神 --top-books 5
```

| Flag | Default | Description |
|---|---|---|
| `--query` | required | Keyword, or a positive Strong's number with `--orig greek`/`hebrew`. |
| `--orig` | `keyword` | Search mode: `keyword`, `greek`, or `hebrew`. |
| `--version` | `unv` | FHL Bible version code. |
| `--range` | `all` | `all`, `nt`, or `ot`. Conflicts with `--from-book`/`--to-book`. |
| `--from-book` | — | First book ID (1–66); must be used with `--to-book`. |
| `--to-book` | — | Last book ID (1–66); must be used with `--from-book`. |
| `--limit` | `100` | Maximum records to return (`0` = auto-paginate and return all matches, capped at 20000). |
| `--offset` | `0` | Records to skip (0-based). |
| `--count-only` | false | Print only the exact total number of matches (one per verse). |
| `--index-only` | false | Print only verse references, without verse text. |
| `--count-by-book` | false | Aggregate: count matches per book instead of listing verses (for ranking; mutually exclusive with other aggregate modes and `--count-only`/`--limit`/`--offset`). |
| `--count-by-chapter` | false | Aggregate: count matches per chapter instead of listing verses. |
| `--top-books` | — | Aggregate: only the N books with the most matches. |
| `--top-chapters` | — | Aggregate: only the N chapters with the most matches. |

| `--simplified` | false | Simplified Chinese. |
| `--output` | `text` | `text` or `json`. |
| `--timeout` | `15s` | Whole-request deadline. |
| `--verbose` | false | Debug logs to stderr. |

### `dict` — original-language dictionary (原文字典)

Fetch a Strong's-number dictionary entry from the FHL `sd.php` API, including Chinese/English text and cognate words (同源字, New Testament only). Use the Strong's numbers shown by the `words` command.

The same number exists in both testaments — G26 is ἀγάπη (agape) but H26 is אֲבִיגַיִל (Abigail) — so prefer the `G`/`H` prefix on `--sn`. A bare number falls back to `--testament` (default `nt`); a prefix that conflicts with an explicit `--testament` is an error.

```powershell
# New Testament Greek G26 (agape)
.\fhl-bible-go.exe dict --sn G26

# Old Testament Hebrew H26 (Abigail) — a different word from G26
.\fhl-bible-go.exe dict --sn H26

# Hebrew H7225 (reshith); bare number + --testament also works
.\fhl-bible-go.exe dict --sn 7225 --testament ot

# JSON output
.\fhl-bible-go.exe dict --sn G26 --output json
```

| Flag | Default | Description |
|---|---|---|
| `--sn` | — | Strong's number: `G26` (NT Greek) or `H26` (OT Hebrew); bare number uses `--testament`. |
| `--testament` | `nt` | For bare `--sn` numbers: `nt` (Greek) or `ot` (Hebrew). |
| `--keyword` | — | Reverse-lookup by keyword (mutually exclusive with `--sn`). |
| `--limit` | `50` | Max entries per section for `--keyword` (`0` = all). |
| `--top` | `200` | List the N most frequent original-language words (1–1000; mutually exclusive with `--sn`/`--keyword`). |
| `--simplified` | false | Simplified Chinese (`--sn` mode only). |
| `--output` | `text` | `text` or `json`. |
| `--timeout` | `15s` | Whole-request deadline. |
| `--verbose` | false | Debug logs to stderr. |

An unknown Strong's number prints a not-found message and exits 0.

Reverse lookup by keyword (mutually exclusive with `--sn`; traditional Chinese or English, no `--simplified`):

```powershell
.\fhl-bible-go.exe dict --keyword 愛
.\fhl-bible-go.exe dict --keyword love --limit 10
.\fhl-bible-go.exe dict --keyword 愛 --testament ot
```

Frequency word list (mutually exclusive with `--sn`/`--keyword`; `--testament` picks Greek/Hebrew):

```powershell
.\fhl-bible-go.exe dict --top 200
.\fhl-bible-go.exe dict --top 50 --testament ot
```

Top results come from the FHL `flash.php` page (rank, word, Chinese gloss, occurrence count). `--top` defaults to 200 and is capped at 1000; `flash.php` returns an empty page above that instead of truncating.

Keyword results come from the FHL `sdict.php` page and include only the 信望愛中文 and English dictionary sections (the 浸宣中文 section is licensed for the FHL site only and is never output). `--limit` (default 50, `0` = all) applies per section.

### `topic` — topical Bible study （主題查經）

Look up Torrey/Nave topical entries via the FHL `st.php` API. Pick exactly one mode: `--query` (keyword substring match on topic names), `--id` (numeric topic ID), or `--list` (browse the topic index). By default only `torrey-zh` (Torrey 中譯） is searched; use `--book all` to search all four books (`torrey-en`, `naves-en`, `torrey-zh`, `naves-zh`). Outline text embeds verse references like `#來 11:1|`, kept verbatim. An empty keyword search includes a hint (JSON `hint` field): try `--book all` when not all books were searched, or note the index may not contain the topic.

```powershell
# Keyword search (default book torrey-zh, limit 10)
.\fhl-bible-go.exe topic --query 信心

# Search all four books, topic names only
.\fhl-bible-go.exe topic --query 信心 --book all --index-only

# Fetch one topic by ID
.\fhl-bible-go.exe topic --id 191

# Browse the topic index (all entries by default)
.\fhl-bible-go.exe topic --list --book torrey-en --limit 5
```

| Flag | Default | Description |
|---|---|---|
| `--query` | — | Keyword matched against topic names (substring). |
| `--book` | `torrey-zh` | `torrey-en`, `naves-en`, `torrey-zh`, `naves-zh`, or `all` (all four books). |
| `--id` | — | Numeric topic ID (e.g. `191` for 信心 in torrey-zh). |
| `--list` | false | List the topic index of the selected book. |
| `--limit` | `10` | Maximum records to show (`0` = all; `--list` defaults to all). |
| `--offset` | `0` | Records to skip (0-based). |
| `--index-only` | false | List id/topic/book only, without outline text. |
| `--count-only` | false | Print only the total match count. |
| `--simplified` | false | Simplified Chinese. |
| `--output` | `text` | `text` or `json`. |
| `--timeout` | `15s` | Whole-request deadline. |
| `--verbose` | false | Debug logs to stderr. |

### `apocrypha` — deuterocanonical books （次經）

Read or search the 15 apocrypha books via the FHL `qsub.php` (read) and `sesub.php` (search) APIs. Pick exactly one mode: `--list-books` (the 15 books), `--book` with `--chapter` (read; `--verse 1` or `1-5`, omit for the whole chapter), or `--query` (keyword search).

Book names accept the Chinese abbreviation, full Chinese name, or English abbreviation (e.g. `馬一`, `瑪喀比傳上卷`, or `1Mc`); an unknown name points you at `--list-books`. Search can be limited with `--from-book`/`--to-book` (same names, must be used together).

Versions are `c1933` (default) or `chdc`; the `chdc` text contains HTML markup, which is stripped before output (both text and JSON). `--simplified` only works with `--query`: `qsub.php` misparses the book name when simplified output is requested (`gb=1` falls back to 拉上）, while `sesub.php` handles it correctly — a traditional keyword still matches and results come back simplified.

```powershell
# List the 15 apocrypha books
.\fhl-bible-go.exe apocrypha --list-books

# Read 1 Maccabees 1:1 (book by English abbreviation; 馬一 / 瑪喀比傳上卷 also work)
.\fhl-bible-go.exe apocrypha --book 1Mc --chapter 1 --verse 1

# Whole chapter, chdc translation (HTML stripped)
.\fhl-bible-go.exe apocrypha --book 比 --chapter 1 --version chdc

# Keyword search (default limit 50), optionally within a book range
.\fhl-bible-go.exe apocrypha --query 敬畏 --limit 2
.\fhl-bible-go.exe apocrypha --query 敬畏 --from-book 馬一 --to-book 比 --simplified
```

| Flag | Default | Description |
|---|---|---|
| `--list-books` | false | List the 15 apocrypha books and exit. |
| `--book` | — | Book: Chinese abbreviation, full name, or English abbreviation (e.g. `馬一`/`瑪喀比傳上卷`/`1Mc`). |
| `--chapter` | — | Chapter number (required with `--book`). |
| `--verse` | (whole chapter) | Verse or range: `1` or `1-5`. |
| `--query` | — | Keyword to search in apocrypha verses. |
| `--from-book` | — | First book of the search range; must be used with `--to-book` (same names as `--book`). |
| `--to-book` | — | Last book of the search range; must be used with `--from-book`. |
| `--limit` | `50` | Maximum search records to return (`0` = no limit parameter, API returns all matches). |
| `--offset` | `0` | Search records to skip. |
| `--index-only` | false | Print only verse references, without verse text (search only). |
| `--count-only` | false | Print only the total number of matches (search only; without an explicit `--limit` no limit is sent, since the API would otherwise cap the count at the limit). |
| `--count-by-book` | false | Aggregate: count matches per book instead of listing verses (for ranking; mutually exclusive with other aggregate modes and `--count-only`/`--limit`/`--offset`). |
| `--count-by-chapter` | false | Aggregate: count matches per chapter instead of listing verses. |
| `--top-books` | — | Aggregate: only the N books with the most matches. |
| `--top-chapters` | — | Aggregate: only the N chapters with the most matches. |
| `--simplified` | false | Simplified Chinese (search only; reading with it is an error, see above). |
| `--version` | `c1933` | Apocrypha translation: `c1933` or `chdc` (HTML markup stripped). |
| `--output` | `text` | `text` or `json`. |
| `--timeout` | `15s` | Whole-request deadline. |
| `--verbose` | false | Debug logs to stderr. |

The 15 books (`--list-books` prints the same table; note 以斯帖補編 uses `engs` `Re`, which only means Esther additions within the apocrypha endpoints):

| ID | 簡稱 | 全名 | engs |
|---|---|---|---|
| 101 | 馬一 | 瑪喀比傳上卷 | `1Mc` |
| 102 | 馬二 | 瑪喀比傳下卷 | `2Mc` |
| 103 | 比 | 多比傳 | `Tb` |
| 104 | 滴 | 猶滴傳 | `Jth` |
| 105 | 便 | 便西拉智訓 | `Sir` |
| 106 | 所 | 所羅門智訓 | `Ws` |
| 107 | 拉上 | 以斯拉續編上卷 | `1Es` |
| 108 | 拉下 | 以斯拉續編下卷 | `2Es` |
| 109 | 巴 | 巴錄書 | `Bar` |
| 110 | 耶信 | 耶利米書信 | `EpJer` |
| 111 | 禱 | 瑪拿西禱言 | `PrM` |
| 112 | 童 | 三童歌 | `STHC` |
| 113 | 蘇 | 蘇撒拿傳 | `Sus` |
| 114 | 勒 | 比勒與大龍 | `Bel` |
| 115 | 斯補 | 以斯帖補編 | `Re` |

### `apostolic-fathers` — Apostolic Fathers （使徒教父著作）

Read or search the 17 Apostolic Fathers works via the FHL `qaf.php` (read) and `seaf.php` (search) APIs. Pick exactly one mode: `--list-books` (the 17 works), `--book` with `--chapter` (read; `--verse 1` or `1-5`, omit for the whole chapter), or `--query` (keyword search). The seven letters of Ignatius are separate works (203–209), and 十二使徒遺訓 is 212.

Book names accept the full Chinese name or English abbreviation (e.g. `革利免一書` or `1 Clem.`); an unknown name points you at `--list-books`. Search can be limited with `--from-book`/`--to-book` (same names, must be used together), and results may include whole-work introductions (shown as 整卷導論， `chap=0`/`sec=0` in JSON). The translation is fixed （黃錫木主編《使徒教父著作》); HTML markup in the text is stripped before output. `--simplified` works in both read and search modes.

```powershell
# List the 17 works
.\fhl-bible-go.exe apostolic-fathers --list-books

# Read 1 Clement 1:1 (book by English abbreviation; 革利免一書 also works)
.\fhl-bible-go.exe apostolic-fathers --book "1 Clem." --chapter 1 --verse 1

# Keyword search (default limit 50), optionally within a work range
.\fhl-bible-go.exe apostolic-fathers --query 敬畏 --limit 2
.\fhl-bible-go.exe apostolic-fathers --query 敬畏 --from-book 革利免一書 --to-book 革利免二書
```

| Flag | Default | Description |
|---|---|---|
| `--list-books` | false | List the 17 works and exit. |
| `--book` | — | Work: full Chinese name or English abbreviation (e.g. `革利免一書`/`1 Clem.`). |
| `--chapter` | — | Chapter number (required with `--book`). |
| `--verse` | (whole chapter) | Verse or range: `1` or `1-5`. |
| `--query` | — | Keyword to search in Apostolic Fathers text. |
| `--from-book` | — | First work of the search range; must be used with `--to-book` (same names as `--book`). |
| `--to-book` | — | Last work of the search range; must be used with `--from-book`. |
| `--limit` | `50` | Maximum search records to return (`0` = no limit parameter, API returns all matches). |
| `--offset` | `0` | Search records to skip. |
| `--index-only` | false | Print only references, without text (search only). |
| `--count-only` | false | Print only the total number of matches (search only). |
| `--count-by-book` | false | Aggregate: count matches per book instead of listing verses (for ranking; mutually exclusive with other aggregate modes and `--count-only`/`--limit`/`--offset`). |
| `--count-by-chapter` | false | Aggregate: count matches per chapter instead of listing verses. |
| `--top-books` | — | Aggregate: only the N books with the most matches. |
| `--top-chapters` | — | Aggregate: only the N chapters with the most matches. |
| `--simplified` | false | Simplified Chinese (read and search). |
| `--output` | `text` | `text` or `json`. |
| `--timeout` | `15s` | Whole-request deadline. |
| `--verbose` | false | Debug logs to stderr. |

The 17 works (`--list-books` prints the same table):

| ID | 全名 | engs |
|---|---|---|
| 201 | 革利免一書 | `1 Clem.` |
| 202 | 革利免二書 | `2 Clem.` |
| 203 | 伊格那丟致以弗所人書 | `Ign. Eph.` |
| 204 | 伊格那丟致馬內夏人書 | `Ign. Mag.` |
| 205 | 伊格那丟致他拉勒人書 | `Ign. Trall.` |
| 206 | 伊格那丟致羅馬人書 | `Ign. Rom.` |
| 207 | 伊格那丟致非拉鐵非人書 | `Ign. Phld.` |
| 208 | 伊格那丟致士每拿人書 | `Ign. Smyrn.` |
| 209 | 伊格那丟致坡旅甲書 | `Ign. Pol.` |
| 210 | 坡旅甲致腓立比人書 | `Pol. Phil.` |
| 211 | 坡旅甲殉道記 | `Mart. Pol.` |
| 212 | 十二使徒遺訓 | `Did.` |
| 213 | 巴拿巴書信 | `Barn.` |
| 214 | 黑馬牧人書 | `Herm.` |
| 215 | 致丟格那妥書 | `Diogn.` |
| 216 | 帕皮亞殘篇 | `Frag. Papias` |
| 217 | 衆長老的傳統 | `Trad. Elders` |

### `places` — places and objects in a verse （地點/物件）

List the places and objects mentioned in a verse via the FHL `sobj.php` API, with coordinates. `--book` accepts a book ID (1–66), Chinese abbreviation, English name, or FHL abbreviation (e.g. `8`, `得`, or `Ruth`); omit `--verse` for the whole chapter (`--verse` also accepts ranges/lists like `1-3` or `1,2`).

Text output shows each record's Chinese/English/modern names, a `[地點]`/`[物件]` marker, the first coordinate (polylines such as rivers are marked `（路線，共 N 點）`), the `exp5` description, and a `[有照片/影音]` marker when photos/media exist (`has_collect=1`). JSON output preserves every field verbatim, including the full `objpath`, and adds a derived `detail_url` deep link per record (FHL object detail page; when `has_collect=1`, photos and collected descriptions are there). Use `--detail <id-or-name>` to fetch one place's detail page as markdown (8000-rune cap, truncation flagged, source cited). Use `--sites-only` to hide objects (`is_site=0`) and list only places. A verse with no places/objects prints a not-found message and exits 0.

```powershell
# Places/objects in Ruth 1:2 (book by ID; 得 or Ruth also work)
.\fhl-bible-go.exe places --book 8 --chapter 1 --verse 2

# Whole chapter, places only
.\fhl-bible-go.exe places --book 1 --chapter 2 --sites-only

# Verse range, JSON output (full objpath polyline)
.\fhl-bible-go.exe places --book 8 --chapter 1 --verse 1-3 --output json
```

| Flag | Default | Description |
|---|---|---|
| `--book` | required | Book ID (1–66), Chinese abbreviation, English name, or FHL abbreviation (e.g. `8`/`得`/`Ruth`). |
| `--chapter` | required | Chapter number. |
| `--verse` | (whole chapter) | Verse expression: `2`, `1-3`, or `1,2`. |
| `--sites-only` | false | Only list places (`is_site=1`), hiding objects. |
| `--output` | `text` | `text` or `json` (JSON keeps the full `objpath` and all fields). |
| `--timeout` | `15s` | Whole-request deadline. |
| `--verbose` | false | Debug logs to stderr. |

### `calendar` — Hebrew calendar (months and feasts)

Static table curated from the FHL MONTH topic (T0003429): 12 months (number, Chinese name/aliases such as 亞筆=尼散 and 以他念=提斯利， English name, approximate Gregorian month, feasts, scripture refs) and 9 feasts (Passover, Unleavened Bread, Firstfruits, Weeks, Trumpets, Day of Atonement, Tabernacles, Purim, Dedication) with dates and scripture references. Approximate Gregorian months only — the lunar calendar drifts yearly, so no exact date conversion; event dating is out of scope.

```powershell
.\fhl-bible-go.exe calendar --month 亞筆
.\fhl-bible-go.exe calendar --feast 住棚節
.\fhl-bible-go.exe calendar --list --output json
```

| Flag | Default | Description |
|---|---|---|
| `--month` | | Month: number 1–12, Chinese name/alias, or English name |
| `--feast` | | Feast name (Chinese or English) |
| `--list` | false | List all 12 months and 9 feasts |
| `--output` | `text` | `text` or `json` |

### `measure` — weights, measures, and money conversion （度量衡換算）

Convert using the six ratio tables from the [FHL measurement page](https://bible.fhl.net/new/measurement.html): `weight`, `length`, `liquid`, `solid`, `ot-money`, and `nt-money`. The tables are embedded, so conversion works offline with no network call. `--unit` accepts the English slug (`talent`, `denarius`, `cubit`, `kg`) or the Chinese name （他連得、一錢銀子、肘、公斤）; output lists the value in every unit of the category plus the source verse references. `--list` enumerates all categories and units.

```powershell
# 200 denarii = 2 minas
.\fhl-bible-go.exe measure --category nt-money --unit denarius --value 200

# 1 talent (weight) = 34 kg; Chinese unit names also work
.\fhl-bible-go.exe measure --category weight --unit 他連得 --value 1

# List all categories and units
.\fhl-bible-go.exe measure --list
```

| Flag | Default | Description |
|---|---|---|
| `--category` | required | `weight` / `length` / `liquid` / `solid` / `ot-money` / `nt-money`. |
| `--unit` | required | Unit slug or Chinese name (see `--list`). |
| `--value` | required | Value to convert (must be positive). |
| `--list` | false | List all categories and units and return (cannot combine with other flags). |
| `--output` | `text` | `text` or `json` (JSON includes `conversions` and `source_refs`). |

### `versions` — list Bible translations （譯本清單）

List the 94 translation version codes from the [FHL homepage](https://bible.fhl.net/index.html), grouped by category （中文譯本、珍本、英文、原文、台語、客語、原住民族語、外語）, plus the `org` alias. Use these codes as `--version` for `verse`/`search`. Rare or partial translations are listed as-is; querying a book they do not contain returns the usual not-found result.

```powershell
# All versions grouped by category
.\fhl-bible-go.exe versions

# One category only
.\fhl-bible-go.exe versions --category 英文

# JSON output (code/name/category)
.\fhl-bible-go.exe versions --output json
```

| Flag | Default | Description |
|---|---|---|
| `--category` | (all) | Only list versions in this category. |
| `--output` | `text` | `text` or `json`. |

### `mcp` — MCP server (stdio / Streamable HTTP / SSE)

Start an [MCP (Model Context Protocol)](https://modelcontextprotocol.io/) server that exposes all fourteen commands (`verse`, `books`, `commentary`, `commentary-search`, `words`, `search`, `dict`, `versions`, `topic`, `apocrypha`, `apostolic-fathers`, `places`, `measure`, `calendar`) as MCP tools.

| Transport | Flag | Protocol | Description |
|---|---|---|---|
| **stdio** | `--protocol stdio` | `2024-11-05` | Default. JSON-RPC on stdin/stdout |
| **http** | `--protocol http` | `2025-03-26` | **Streamable HTTP** (stateless, current mainstream). POST `/mcp` |
| **sse** | `--protocol sse` | `2024-11-05` | Legacy HTTP+SSE. GET `/sse` + POST `/message` |

```powershell
# stdio (default)
.\fhl-bible-go.exe mcp

# Streamable HTTP (stateless, recommended for network deployment)
.\fhl-bible-go.exe mcp --protocol http --host 0.0.0.0 --port 10000

# Legacy HTTP+SSE
.\fhl-bible-go.exe mcp --protocol sse --port 10000 --verbose
```

| Flag | Default | Env var | Description |
|---|---|---|---|
| `--protocol` | `stdio` | `FHL_MCP_PROTOCOL` | Transport: `stdio`, `http`, or `sse` |
| `--host` | `127.0.0.1` | `FHL_MCP_HOST` | Listen host (http/sse only); loopback by default, pass `--host 0.0.0.0` explicitly to expose beyond loopback |
| `--port` | `10000` | `FHL_MCP_PORT` | Listen port (http/sse only) |
| `--timeout` | `15s` | `FHL_MCP_TIMEOUT` | Per-request tool call timeout |
| `--verbose` | `false` | `FHL_MCP_VERBOSE` | Debug logs (Info level always active) |

> Security boundary: the HTTP/SSE transports have no built-in authentication; expose them only on trusted networks or behind a reverse proxy (rate limiting/auth). The server rejects non-loopback browser `Origin` headers (DNS-rebinding defense) and bounds request size, SSE sessions, and concurrent tool calls. Input bounds: `limit` 0-500 (0 = all), `offset` ≤ 1,000,000, query strings ≤ 512 bytes, commentary sources limited to the 7 valid IDs (`commentary --list-sources`).

#### Streamable HTTP (`--protocol http`)

Single stateless endpoint — no session management, no persistent connection required:

```bash
# Start server
fhl-bible-go mcp --protocol http --port 10000

# Call tools directly
curl -X POST http://localhost:10000/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"books","arguments":{}}}'
```

#### Claude Desktop integration (stdio)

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

#### Available MCP tools

| Tool | Description |
|---|---|
| `verse` | Fetch Bible verses. Args: `book`+`chapter` (+`verse`?, `version`?, `simplified`?, `strong`?) or `ref`? (reference string like `約 3:16`; mutually exclusive with book/chapter/verse/strong/simplified) |
| `books` | List all 66 books. No required args. |
| `commentary` | Fetch verse commentary. Args: `book` (int), `chapter` (int), `verse`? (int, default 0), `sources`? (int array; multiple allowed for comparison, e.g. `[1,2,3,4]`, `4` = 串珠; omitting returns default source `3` only), `list_sources`? (bool, list valid sources as JSON), `simplified`? (bool) |
| `words` | Fetch original-language word analysis. Args: `book` (int), `chapter` (int), `verse` (int, required), `simplified`? (bool) |
| `search` | Search verses by keyword or Strong's number; returns JSON (with `total_count`/`offset`/`limit`/`has_more`/`truncated` metadata; `count_only` adds `count_method`). Args: `query` (string, required), `orig`? (`keyword`/`greek`/`hebrew`), `version`? (string, default `unv`), `range`? (`all`/`nt`/`ot`), `from_book`?/`to_book`? (int), `limit`? (int, default 100), `offset`? (int), `count_only`?/`index_only`?/`simplified`? (bool), aggregate `count_by_book`?/`count_by_chapter`? (bool), `top_books`?/`top_chapters`? (int, ranking without verse text) |
| `dict` | Fetch dictionary entry by Strong's number, or reverse-lookup by keyword (JSON). Args: `sn`? (string `G26`/`H26` preferred, or int), `keyword`? (string, mutually exclusive with `sn`, no `simplified`), `limit`? (int, per section, default 50), `testament`? (`nt`/`ot`), `top`? (int, frequency word list, default 200, max 1000, mutually exclusive with `sn`/`keyword`), `simplified`? (bool, sn mode only) |
| `commentary_search` | Search commentary text by keyword (JSON `{total, offset, limit, record}`, locations only). Args: `query` (string, required), `sources`? (int array, default `[3]` = 信望愛站註釋）, `limit`? (int, default 50, max 500, 0 = all), `offset`? (int), `simplified`? (bool) |
| `topic` | Look up Torrey/Nave topical entries (JSON `{total, offset, limit, record}`). Args: exactly one of `query`? (string), `id`? (int), `list`? (bool); `book`? (`torrey-en`/`naves-en`/`torrey-zh` default/`naves-zh`/`all`), `limit`? (int, default 10 or all with list, 0 = all), `offset`? (int), `index_only`?/`count_only`?/`simplified`? (bool), aggregate `count_by_book`?/`count_by_chapter`? (bool), `top_books`?/`top_chapters`? (int) |
| `apocrypha` | Read/search apocrypha （次經） verses (JSON). Args: exactly one of `list_books`? (bool), `book`? (string: 簡稱/全名/engs, e.g. `馬一`/`瑪喀比傳上卷`/`1Mc`; the tool description lists all 15) with `chapter` (int) and `verse`? (`1`/`1-5`), or `query`? (string); `from_book`?/`to_book`? (string, search range), `limit`? (int, default 50), `offset`? (int), `index_only`?/`count_only`?/`simplified`? (bool, search only), aggregate `count_by_book`?/`count_by_chapter`? (bool), `top_books`?/`top_chapters`? (int), `version`? (`c1933` default/`chdc`, HTML stripped) |
| `apostolic_fathers` | Read/search Apostolic Fathers （使徒教父著作） (JSON). Args: exactly one of `list_books`? (bool), `book`? (string: 全名/engs, e.g. `革利免一書`/`1 Clem.`; the tool description lists all 17) with `chapter` (int) and `verse`? (`1`/`1-5`), or `query`? (string); `from_book`?/`to_book`? (string, search range), `limit`? (int, default 50), `offset`? (int), `index_only`?/`count_only`?/`simplified`? (bool) |
| `places` | List places/objects in a verse via sobj.php (JSON, full `objpath`). Args: `book` (int ID 1–66 or string 簡稱/English/engs, e.g. `8`/`得`/`Ruth`, required), `chapter` (int, required), `verse`? (`2`/`1-3`/`1,2`; omit for whole chapter), `sites_only`? (bool, hide objects), `detail`? (string, one place id/name, fetch detail markdown); each record includes `detail_url` |
| `versions` | List 94 translation version codes with names/categories as JSON. Args: `category`? (string) |

### `--version` — show program version

```powershell
.\fhl-bible-go.exe --version
# fhl-bible-go v0.2.0 (go1.27.0, windows/amd64)
```

Release builds show the release tag. Intermediate builds never pretend to be a release: PR artifacts and local builds show `dev (commit <short>, <date>)` (with `, dirty` for uncommitted changes), or `dev (unknown)` when no VCS info is embedded. Note this is the **program** version flag; Bible translation codes are selected with each command's `--version` option where applicable.

## Docker

Pre-built images are published to the [GitHub Container Registry](https://ghcr.io/cwchiu/fhl-bible-go) via GitHub Actions.

### Image tags

| Event | Tags produced |
|---|---|
| Push to `main` branch | `ghcr.io/cwchiu/fhl-bible-go:main` |
| Push tag `v1.2.3` | `ghcr.io/cwchiu/fhl-bible-go:1.2.3`, `:1.2`, `:latest` |

`main` is the **development** build; version tags are **release** builds.

### Pull and run

```bash
# Latest release
docker pull ghcr.io/cwchiu/fhl-bible-go:latest

# Development build
docker pull ghcr.io/cwchiu/fhl-bible-go:main

# Fetch Genesis 1:1
docker run --rm ghcr.io/cwchiu/fhl-bible-go:latest verse --book 1 --chapter 1 --verse 1

# Run as MCP Streamable HTTP server on port 10000
docker run --rm -p 10000:10000 ghcr.io/cwchiu/fhl-bible-go:latest \
  mcp --protocol http --host 0.0.0.0 --port 10000
```

### CI workflow (`.github/workflows/docker-publish.yml`)

| Step | Detail |
|---|---|
| **Trigger** | Push to `main` or any `v*` tag |
| **Test** | `go vet ./...` + `go test ./...` on `golang:1.27` |
| **Build** | Multi-stage Docker build (Go 1.27 builder → `distroless/static-debian12`) |
| **Platforms** | `linux/amd64` + `linux/arm64` |
| **Auth** | `GITHUB_TOKEN` — no extra secrets needed |
| **Cache** | GitHub Actions cache (`type=gha`) for faster rebuilds |

A push is blocked if any test fails — the `build-push` job depends on `test`.

## Releases

Pushing a tag matching `v*` runs `.github/workflows/release.yml`. The workflow
tests the project and creates a GitHub Release containing the precompiled
archives, `checksums.txt`, and its detached signature `checksums.txt.sig`.
The existing Docker workflow also publishes versioned container images for the
same tag.

Configure these repository secrets before creating a release:

| Secret | Value |
|---|---|
| `GPG_PRIVATE_KEY` | ASCII-armored private signing key |
| `GPG_PASSPHRASE` | Passphrase for the private key |

Create and push a release tag:

```bash
git tag v1.2.3
git push origin v1.2.3
```

Import the trusted public key through a separate trusted channel, then verify
the checksum manifest before checking an archive:

```bash
gpg --verify checksums.txt.sig checksums.txt

# Linux: verifies any listed archives present in the current directory
sha256sum --ignore-missing --check checksums.txt

# macOS: replace the filename with the downloaded archive
grep "fhl-bible-go_1.2.3_darwin_arm64.tar.gz" checksums.txt | shasum -a 256 --check
```

On Windows PowerShell, compare the downloaded archive hash with its line in
`checksums.txt`:

```powershell
(Get-FileHash .\fhl-bible-go_1.2.3_windows_amd64.zip -Algorithm SHA256).Hash.ToLower()
Select-String "fhl-bible-go_1.2.3_windows_amd64.zip" .\checksums.txt
```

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

Invisible-Unicode scan (GlassWorm-class injection defense; single-file Python, stdlib only, zero dependencies):

```powershell
python scripts/scan_invisible_unicode.py .
```

HIGH findings (Variation Selectors Supplement U+E0100-E01EF, Tags U+E0000-E007F) fail by default (exit 1); MEDIUM findings (U+FE00-FE0D, bidi controls, zero-width characters, BOM not at file start) are report-only unless `--fail-on medium` is given. U+FE0E/U+FE0F and U+200C/U+200D are not flagged (normally required by emoji and several scripts).

Fuzz targets (paging, MCP argument parsing, CLI parsing, upstream response validation) run their seed corpora under `go test`; short fuzzing example: `go test ./internal/output/ -run '^$' -fuzz FuzzPageBounds -fuzztime=30s`.

Scenario-pack behavior consistency tests (issue #61): `tests/scenario/<id>/scenario.json` is the single source of truth; each step runs through both the CLI and MCP entry points against `fixtures/*.json` upstream stubs (endpoint and capture date recorded, sanitized, CI never calls the real upstream), with full-field canonical comparison and upstream-call ledger assertions. Intentional asymmetries must be registered in `allow_diff` (path + reason + issue; validation rejects entries without a reason). Runs under `go test ./...`; run alone with `go test ./tests/scenario/ -v`. To add a scenario: copy a scenario directory, edit id/steps/fixtures, and run the tests green; new tools or parameters need at least one scenario in the same PR.
