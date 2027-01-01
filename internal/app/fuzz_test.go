package app

import (
	"strconv"
	"strings"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// FuzzParseSourceIDs: arbitrary strings must not panic; accepted IDs are
// positive canonical integers, and any list passing SCQuery.Validate is
// within the commentary source allowlist.
func FuzzParseSourceIDs(f *testing.F) {
	for _, s := range []string{"", "3", "3,4", "1,2,3,4,8,9,10", "5", "0", "-1", "03", "3,,4", " 3 , 4 ", "9999999999999999999999", "3,3"} {
		f.Add(s)
	}
	allow := map[int]bool{1: true, 2: true, 3: true, 4: true, 8: true, 9: true, 10: true}
	f.Fuzz(func(t *testing.T, s string) {
		ids, err := parseSourceIDs(s)
		if err != nil {
			if ids != nil {
				t.Fatalf("error case returned ids %v", ids)
			}
			return
		}
		for _, id := range ids {
			if id < 1 {
				t.Fatalf("non-positive id %d from %q", id, s)
			}
		}
		// Round-trip: canonical join re-parses to the same list.
		parts := make([]string, len(ids))
		for i, id := range ids {
			parts[i] = strconv.Itoa(id)
		}
		again, err := parseSourceIDs(strings.Join(parts, ","))
		if err != nil || len(again) != len(ids) {
			t.Fatalf("round-trip failed for %q: %v %v", s, again, err)
		}
		// If full query validation passes, every ID is allowlisted.
		q := fhl.SCQuery{Book: 1, Chapter: 1, Verse: 1, Sources: ids}
		if q.Validate() == nil {
			for _, id := range ids {
				if !allow[id] {
					t.Fatalf("validated id %d not in allowlist (input %q)", id, s)
				}
			}
		}
	})
}
