package fhl

import "fmt"

// Input bounds applied by every Validate (issue #55). They exist so a
// hostile or buggy MCP/CLI caller cannot force unbounded upstream
// requests, huge URLs, or integer-overflow panics downstream. Existing
// semantics are preserved: where limit=0 means "all matches", 0 stays
// legal and only values above MaxLimit are rejected.
const (
	// MaxLimit caps an explicit page size. Upstream pages are at most
	// 500 records; use limit=0 (all, auto-paginated with its own cap)
	// or offset paging for more.
	MaxLimit = 500
	// MaxOffset caps paging offsets; no corpus here has anywhere near
	// this many records, and the bound keeps offset arithmetic safe.
	MaxOffset = 1000000
	// MaxQueryBytes caps free-text query/keyword strings.
	MaxQueryBytes = 512
	// MaxRefBytes caps reference/version/verse-expression strings.
	MaxRefBytes = 256
)

// ValidCommentarySourceIDs is the allowlist of commentary source IDs
// (sc.php?validbook=1). Anything else is rejected before it reaches
// the upstream API.
var ValidCommentarySourceIDs = []int{1, 2, 3, 4, 8, 9, 10}

func validateLimitOffset(wrap error, limit, offset int) error {
	if limit < 0 {
		return fmt.Errorf("%w: limit must not be negative (0 = all matches)", wrap)
	}
	if limit > MaxLimit {
		return fmt.Errorf("%w: limit must be at most %d (0 = all matches; use offset to page beyond %d)",
			wrap, MaxLimit, MaxLimit)
	}
	if offset < 0 {
		return fmt.Errorf("%w: offset must not be negative", wrap)
	}
	if offset > MaxOffset {
		return fmt.Errorf("%w: offset must be at most %d", wrap, MaxOffset)
	}
	return nil
}

func validateStringLen(wrap error, field, value string, max int) error {
	if len(value) > max {
		return fmt.Errorf("%w: %s must be at most %d bytes (got %d); shorten it and retry",
			wrap, field, max, len(value))
	}
	return nil
}

// validateCommentarySources enforces the source-ID allowlist, the
// count bound, and no duplicates. Empty is allowed here; callers that
// require at least one source check that themselves.
func validateCommentarySources(wrap error, sources []int) error {
	if len(sources) > len(ValidCommentarySourceIDs) {
		return fmt.Errorf("%w: at most %d commentary sources (valid IDs %v; list them with commentary --list-sources)",
			wrap, len(ValidCommentarySourceIDs), ValidCommentarySourceIDs)
	}
	seen := make(map[int]bool, len(sources))
	for _, source := range sources {
		valid := false
		for _, id := range ValidCommentarySourceIDs {
			if source == id {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("%w: invalid commentary source ID %d (valid IDs %v; list them with commentary --list-sources)",
				wrap, source, ValidCommentarySourceIDs)
		}
		if seen[source] {
			return fmt.Errorf("%w: duplicate source ID %d", wrap, source)
		}
		seen[source] = true
	}
	return nil
}
