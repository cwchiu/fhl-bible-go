package output

import (
	"math"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// FuzzPageBounds verifies overflow-safe paging bounds (issue #57/#55):
// for any limit/offset, 0 <= start <= end <= total and no panic.
func FuzzPageBounds(f *testing.F) {
	f.Add(10, 5, 0)
	f.Add(10, 0, 0)
	f.Add(2, math.MaxInt, 1)
	f.Add(2, math.MaxInt, math.MaxInt)
	f.Add(0, math.MaxInt, 1)
	f.Add(5, -1, -1)
	f.Add(5, 3, math.MinInt)
	f.Fuzz(func(t *testing.T, total, limit, offset int) {
		// total is a slice length in production: model 0..999.
		total = ((total % 1000) + 1000) % 1000
		start, end := pageBounds(total, limit, offset)
		if start < 0 || start > end || end > total {
			t.Fatalf("pageBounds(%d,%d,%d)=(%d,%d) violates 0<=start<=end<=total", total, limit, offset, start, end)
		}
		if limit > 0 && end-start > limit {
			t.Fatalf("page size %d exceeds limit %d", end-start, limit)
		}
	})
}

// FuzzNewTopicPage verifies topic paging never panics on extreme
// limit/offset and returns at most the available records.
func FuzzNewTopicPage(f *testing.F) {
	f.Add(3, 2, 1)
	f.Add(3, math.MaxInt, 1)
	f.Add(0, math.MaxInt, math.MaxInt)
	f.Add(5, -5, -5)
	f.Fuzz(func(t *testing.T, n, limit, offset int) {
		n = ((n % 100) + 100) % 100
		recs := make([]fhl.TopicRec, n)
		page := NewTopicPage(fhl.STResponse{RecordCount: n, Records: recs}, fhl.STQuery{}, limit, offset, true)
		if len(page.Records) > n {
			t.Fatalf("returned %d records from %d", len(page.Records), n)
		}
	})
}

// FuzzNewCommentarySearchPage is the commentary-search counterpart.
func FuzzNewCommentarySearchPage(f *testing.F) {
	f.Add(3, 2, 1)
	f.Add(3, math.MaxInt, 1)
	f.Add(0, math.MaxInt, math.MaxInt)
	f.Add(5, -5, -5)
	f.Fuzz(func(t *testing.T, n, limit, offset int) {
		n = ((n % 100) + 100) % 100
		recs := make([]fhl.CommentarySearchRec, n)
		page := NewCommentarySearchPage(fhl.SSCResponse{RecordCount: n, Records: recs}, limit, offset)
		if len(page.Records) > n {
			t.Fatalf("returned %d records from %d", len(page.Records), n)
		}
		if page.Records == nil {
			t.Fatal("records must be non-nil for JSON []")
		}
	})
}
