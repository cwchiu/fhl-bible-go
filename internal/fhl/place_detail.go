package fhl

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// PlaceDetailURL builds the FHL object detail page deep link for a
// places record ID. Photos/media and collected descriptions live on
// that page; direct media file URLs cannot be derived from the ID.
func PlaceDetailURL(id int) string {
	if id <= 0 {
		return ""
	}
	return "https://bible.fhl.net/object/sd.php?gb=0&LIMIT=" + strconv.Itoa(id)
}

// PlaceDetail is a places detail page converted to markdown.
type PlaceDetail struct {
	ID        int    `json:"id"`
	DetailURL string `json:"detail_url"`
	Source    string `json:"source"`
	Markdown  string `json:"markdown"`
	Truncated bool   `json:"truncated"`
}

// MaxPlaceDetailRunes caps converted markdown length.
const MaxPlaceDetailRunes = 8000

// PlaceDetailFetcher retrieves a detail page as markdown.
type PlaceDetailFetcher interface {
	FetchPlaceDetail(context.Context, int) (PlaceDetail, error)
}

// FetchPlaceDetail downloads the detail page and converts it to
// markdown, truncated to MaxPlaceDetailRunes.
func (c *PlacesClient) FetchPlaceDetail(ctx context.Context, id int) (PlaceDetail, error) {
	detailURL := PlaceDetailURL(id)
	if detailURL == "" {
		return PlaceDetail{}, fmt.Errorf("%w: detail id must be positive", ErrInvalidPlacesQuery)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, detailURL, nil)
	if err != nil {
		return PlaceDetail{}, err
	}
	req.Header.Set("Accept", "text/html")
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return PlaceDetail{}, fmt.Errorf("request place detail: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return PlaceDetail{}, httpStatusError(resp)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, c.maxResponseBytes))
	if err != nil {
		return PlaceDetail{}, err
	}
	md, truncated := TruncateRunes(HTMLToMarkdown(string(body), detailURL), MaxPlaceDetailRunes)
	return PlaceDetail{ID: id, DetailURL: detailURL, Source: detailURL, Markdown: md, Truncated: truncated}, nil
}

// TruncateRunes caps s at max runes.
func TruncateRunes(s string, max int) (string, bool) {
	r := []rune(s)
	if len(r) <= max {
		return s, false
	}
	return string(r[:max]), true
}

var (
	reScriptStyle = regexp.MustCompile(`(?is)<(script|style)[^>]*>.*?</(script|style)>`)
	reTitle       = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	reImg         = regexp.MustCompile(`(?is)<img[^>]*\bsrc=["']([^"']+)["'][^>]*>`)
	reImgAlt      = regexp.MustCompile(`(?is)\balt=["']([^"']*)["']`)
	reLink        = regexp.MustCompile(`(?is)<a[^>]*\bhref=["']([^"']+)["'][^>]*>(.*?)</a>`)
	reBreak       = regexp.MustCompile(`(?i)<br\s*/?>|</(p|tr|table|div|h[1-6]|li)>`)
	reCell        = regexp.MustCompile(`(?i)</t[dh]>`)
	reTag         = regexp.MustCompile(`(?s)<[^>]+>`)
	reBlankLines  = regexp.MustCompile(`\n{3,}`)
	reSpaces      = regexp.MustCompile(`[ \t]+`)
)

// HTMLToMarkdown converts the legacy FHL detail page HTML to markdown
// with stdlib regex only: title becomes a heading, links keep their
// text and absolute URL, images become ![alt](url), table cells are
// separated by " | ".
func HTMLToMarkdown(doc, base string) string {
	doc = reScriptStyle.ReplaceAllString(doc, "")
	title := ""
	if m := reTitle.FindStringSubmatch(doc); m != nil {
		title = strings.TrimSpace(cleanText(m[1]))
	}
	doc = reImg.ReplaceAllStringFunc(doc, func(tag string) string {
		src := reImg.FindStringSubmatch(tag)[1]
		alt := ""
		if m := reImgAlt.FindStringSubmatch(tag); m != nil {
			alt = m[1]
		}
		resolved := resolveURL(base, src)
		if resolved == "" {
			return ""
		}
		return "\n![" + alt + "](" + resolved + ")\n"
	})
	doc = reLink.ReplaceAllStringFunc(doc, func(tag string) string {
		m := reLink.FindStringSubmatch(tag)
		text := strings.TrimSpace(cleanText(m[2]))
		href := resolveURL(base, html.UnescapeString(m[1]))
		if href == "" {
			// Non-http(s) scheme (javascript:, data:, ...): keep the
			// visible text, drop the link target (issue #55).
			return text
		}
		if text == "" {
			text = href
		}
		return "[" + text + "](" + href + ")"
	})
	doc = reCell.ReplaceAllString(doc, " | ")
	doc = reBreak.ReplaceAllString(doc, "\n")
	doc = cleanText(doc)
	lines := strings.Split(doc, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(reSpaces.ReplaceAllString(line, " "))
		line = strings.Trim(line, "| ")
		if line != "" {
			out = append(out, line)
		}
	}
	body := reBlankLines.ReplaceAllString(strings.Join(out, "\n"), "\n\n")
	if title != "" {
		return "# " + title + "\n\n" + body
	}
	return body
}

func cleanText(s string) string {
	return html.UnescapeString(reTag.ReplaceAllString(s, ""))
}

// resolveURL resolves ref against base and returns "" unless the
// result is an http/https URL, so markdown output never carries
// javascript:/data:/file: link targets from upstream HTML.
func resolveURL(base, ref string) string {
	b, err := url.Parse(base)
	if err != nil {
		return ""
	}
	r, err := url.Parse(strings.TrimSpace(ref))
	if err != nil {
		return ""
	}
	resolved := b.ResolveReference(r)
	if resolved.Scheme != "http" && resolved.Scheme != "https" {
		return ""
	}
	return resolved.String()
}

// MatchPlaceDetail selects exactly one record by numeric ID or by
// name substring (Chinese/English/modern name) for --detail mode.
func MatchPlaceDetail(records []PlaceRec, selector string) (PlaceRec, error) {
	selector = strings.TrimSpace(selector)
	var matches []PlaceRec
	if id, err := strconv.Atoi(selector); err == nil {
		for _, rec := range records {
			if int(rec.ID) == id {
				matches = append(matches, rec)
			}
		}
	} else {
		for _, rec := range records {
			for _, name := range []string{rec.CName, rec.C1Name, rec.C2Name, rec.EName, rec.MName, rec.Other} {
				if name != "" && strings.Contains(name, selector) {
					matches = append(matches, rec)
					break
				}
			}
		}
	}
	if len(matches) == 0 {
		return PlaceRec{}, fmt.Errorf("%w: --detail %q matches no place in this result; run places without --detail first to see names/ids", ErrInvalidPlacesQuery, selector)
	}
	if len(matches) > 1 {
		return PlaceRec{}, fmt.Errorf("%w: --detail %q matches %d places; specify a single id", ErrInvalidPlacesQuery, selector, len(matches))
	}
	return matches[0], nil
}
