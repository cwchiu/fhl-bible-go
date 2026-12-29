package fhl

import (
	"math"
	"strings"
	"testing"
)

// Issue #55 input bounds: every Validate rejects over-limit values
// while preserving limit=0 (all matches) semantics.
func TestValidateInputBounds(t *testing.T) {
	long := strings.Repeat("a", MaxQueryBytes+1)
	cases := []struct {
		name string
		err  error
	}{
		{"search limit overflow", SEQuery{Query: "神", Limit: math.MaxInt}.Validate()},
		{"search limit >500", SEQuery{Query: "神", Limit: MaxLimit + 1}.Validate()},
		{"search offset overflow", SEQuery{Query: "神", Offset: math.MaxInt}.Validate()},
		{"search query too long", SEQuery{Query: long}.Validate()},
		{"apocrypha limit >500", SESubQuery{Query: "神", Limit: MaxLimit + 1}.Validate()},
		{"apocrypha query too long", SESubQuery{Query: long}.Validate()},
		{"af limit >500", SEAFQuery{Query: "神", Limit: MaxLimit + 1}.Validate()},
		{"af query too long", SEAFQuery{Query: long}.Validate()},
		{"commentary source not allowlisted", SCQuery{Book: 1, Chapter: 1, Sources: []int{5}}.Validate()},
		{"commentary too many sources", SCQuery{Book: 1, Chapter: 1, Sources: []int{1, 2, 3, 4, 8, 9, 10, 1}}.Validate()},
		{"commentary-search source not allowlisted", SSCQuery{Query: "神", Sources: []int{99}}.Validate()},
		{"commentary-search query too long", SSCQuery{Query: long, Sources: []int{3}}.Validate()},
		{"topic keyword too long", STQuery{Book: TopicTorreyZH, Keyword: long}.Validate()},
		{"dict keyword too long", DictKeywordQuery{Testament: DictNT, Keyword: long}.Validate()},
		{"ref too long", QSBQuery{Ref: strings.Repeat("a", MaxRefBytes+1), Version: "unv"}.Validate()},
		{"top-books too large", SEQuery{Query: "神", Aggregate: AggregateOptions{TopBooks: MaxLimit + 1}}.Validate()},
	}
	for _, tc := range cases {
		if tc.err == nil {
			t.Errorf("%s: want error, got nil", tc.name)
		}
	}

	// limit=0 (all) and boundary values stay legal.
	valid := []struct {
		name string
		err  error
	}{
		{"search limit 0", SEQuery{Query: "神", Limit: 0}.Validate()},
		{"search limit 500", SEQuery{Query: "神", Limit: MaxLimit}.Validate()},
		{"apocrypha limit 0", SESubQuery{Query: "神", Limit: 0}.Validate()},
		{"af limit 0", SEAFQuery{Query: "神", Limit: 0}.Validate()},
		{"commentary all valid sources", SCQuery{Book: 1, Chapter: 1, Sources: ValidCommentarySourceIDs}.Validate()},
		{"commentary-search valid sources", SSCQuery{Query: "神", Sources: []int{3, 4}}.Validate()},
	}
	for _, tc := range valid {
		if tc.err != nil {
			t.Errorf("%s: want nil, got %v", tc.name, tc.err)
		}
	}
}

func TestHTMLToMarkdownSchemeAllowlist(t *testing.T) {
	doc := `<a href="javascript:alert(1)">click</a> <a href="https://example.com/x">ok</a> <img src="data:image/png;base64,AAAA" alt="bad"> <img src="/a.png" alt="good">`
	md := HTMLToMarkdown(doc, "https://bible.fhl.net/object/sd.php?LIMIT=2")
	for _, bad := range []string{"javascript:", "data:image"} {
		if strings.Contains(md, bad) {
			t.Errorf("markdown must not contain %q: %q", bad, md)
		}
	}
	for _, want := range []string{"click", "[ok](https://example.com/x)", "![good](https://bible.fhl.net/a.png)"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown missing %q: %q", want, md)
		}
	}
}
