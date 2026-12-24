package fhl

import (
	"strings"
	"testing"
)

func TestPlaceDetailURL(t *testing.T) {
	if got := PlaceDetailURL(2); got != "https://bible.fhl.net/object/sd.php?gb=0&LIMIT=2" {
		t.Errorf("got %q", got)
	}
	if got := PlaceDetailURL(0); got != "" {
		t.Errorf("id 0 got %q", got)
	}
}

func TestHTMLToMarkdown(t *testing.T) {
	doc := `<html><head><title>Search Result : Bethlehem</title><style>x{}</style></head><body>
<table><tr><td>和合本</td><td>伯利恆</td></tr>
<tr><td>相關連結</td><td><a href="sd.php?gb=0&LIMIT=1167">1167</a></td></tr></table>
<img src="media/img/small/0/145_1.jpg" alt="主誕堂">
<script>alert(1)</script></body></html>`
	md := HTMLToMarkdown(doc, "https://bible.fhl.net/object/sd.php?gb=0&LIMIT=2")
	for _, want := range []string{"# Search Result : Bethlehem", "伯利恆", "[1167](https://bible.fhl.net/object/sd.php?gb=0&LIMIT=1167)", "![主誕堂](https://bible.fhl.net/object/media/img/small/0/145_1.jpg)"} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q in:\n%s", want, md)
		}
	}
	if strings.Contains(md, "alert") {
		t.Errorf("script leaked:\n%s", md)
	}
}

func TestTruncateRunes(t *testing.T) {
	s, truncated := TruncateRunes(strings.Repeat("伯", 9000), MaxPlaceDetailRunes)
	if !truncated || len([]rune(s)) != MaxPlaceDetailRunes {
		t.Errorf("truncated=%v len=%d", truncated, len([]rune(s)))
	}
	if _, truncated := TruncateRunes("短", MaxPlaceDetailRunes); truncated {
		t.Error("short string marked truncated")
	}
}

func TestMatchPlaceDetail(t *testing.T) {
	recs := []PlaceRec{{ID: 2, CName: "伯利恆", EName: "Bethlehem"}, {ID: 3, CName: "伯特利"}}
	if rec, err := MatchPlaceDetail(recs, "伯利恆"); err != nil || rec.ID != 2 {
		t.Errorf("name match: %v %v", rec, err)
	}
	if rec, err := MatchPlaceDetail(recs, "3"); err != nil || rec.ID != 3 {
		t.Errorf("id match: %v %v", rec, err)
	}
	if _, err := MatchPlaceDetail(recs, "伯"); err == nil {
		t.Error("ambiguous selector should error")
	}
	if _, err := MatchPlaceDetail(recs, "耶路撒冷"); err == nil {
		t.Error("no match should error")
	}
}
