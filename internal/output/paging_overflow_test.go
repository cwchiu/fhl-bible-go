package output

import (
	"math"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// Issue #55 (High): limit=math.MaxInt with offset>=1 overflowed
// start+limit and panicked in makeslice.
func TestNewTopicPageLimitOverflow(t *testing.T) {
	resp := fhl.STResponse{RecordCount: 2, Records: []fhl.TopicRec{{ID: "a"}, {ID: "b"}}}
	page := NewTopicPage(resp, fhl.STQuery{}, math.MaxInt, 1, false)
	if len(page.Records) != 1 || page.Records[0].ID != "b" {
		t.Errorf("want last record only, got %+v", page.Records)
	}
	page = NewTopicPage(resp, fhl.STQuery{}, math.MaxInt, math.MaxInt, false)
	if len(page.Records) != 0 {
		t.Errorf("want no records, got %+v", page.Records)
	}
}

func TestNewCommentarySearchPageLimitOverflow(t *testing.T) {
	resp := fhl.SSCResponse{RecordCount: 2, Records: []fhl.CommentarySearchRec{{Title: "a"}, {Title: "b"}}}
	page := NewCommentarySearchPage(resp, math.MaxInt, 1)
	if len(page.Records) != 1 || page.Records[0].Title != "b" {
		t.Errorf("want last record only, got %+v", page.Records)
	}
}
