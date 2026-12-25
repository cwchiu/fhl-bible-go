package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

func topicResponse() fhl.STResponse {
	return fhl.STResponse{
		Status: "success", RecordCount: 3,
		Records: []fhl.TopicRec{
			{Book: 2, ID: "T0000191", Topic: "信心", Text: " - 是所望之事的實底\r\n     #來 11:1|"},
			{Book: 3, ID: "T0001788", Topic: "虛妄的信心", Text: " - 他恃自己"},
			{Book: 3, ID: "T0001783", Topic: "信心", Text: " - 內容"},
		},
	}
}

func TestRenderTopic_TextPaging(t *testing.T) {
	var buf bytes.Buffer
	page := NewTopicPage(topicResponse(), fhl.STQuery{Book: fhl.TopicTorreyZH, Keyword: "信心"}, 2, 0, false)
	if err := RenderTopic(&buf, FormatText, page, false, false); err != nil {
		t.Fatalf("RenderTopic error: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"共 3 筆，顯示 1–2", "T0000191 信心 [torrey-zh]", "#來 11:1|", "T0001788 虛妄的信心 [naves-zh]"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q: %q", want, out)
		}
	}
	if strings.Contains(out, "T0001783") {
		t.Errorf("limit 2 must hide third record: %q", out)
	}
}

func TestRenderTopic_IndexOnlyAndCountOnly(t *testing.T) {
	var buf bytes.Buffer
	page := NewTopicPage(topicResponse(), fhl.STQuery{Book: fhl.TopicTorreyZH, Keyword: "信心"}, 0, 0, true)
	if err := RenderTopic(&buf, FormatText, page, true, false); err != nil {
		t.Fatalf("RenderTopic error: %v", err)
	}
	if strings.Contains(buf.String(), "實底") {
		t.Errorf("index-only must omit outline text: %q", buf.String())
	}
	if page.Records[0].Text != "" {
		t.Errorf("index-only page must strip text, got %q", page.Records[0].Text)
	}

	buf.Reset()
	if err := RenderTopic(&buf, FormatText, page, false, true); err != nil {
		t.Fatalf("RenderTopic count-only error: %v", err)
	}
	if buf.String() != "3\n" {
		t.Errorf("count-only text must be just the count, got %q", buf.String())
	}

	buf.Reset()
	if err := RenderTopic(&buf, FormatJSON, page, false, true); err != nil {
		t.Fatalf("RenderTopic count-only JSON error: %v", err)
	}
	if !strings.Contains(buf.String(), `"total": 3`) {
		t.Errorf("count-only JSON must carry total, got %q", buf.String())
	}
}

func TestNewTopicPage_OffsetBeyond(t *testing.T) {
	page := NewTopicPage(topicResponse(), fhl.STQuery{Book: fhl.TopicTorreyZH, Keyword: "信心"}, 10, 99, false)
	if len(page.Records) != 0 || page.Records == nil {
		t.Errorf("offset beyond total must give empty non-nil records, got %+v", page)
	}
	var buf bytes.Buffer
	if err := RenderTopic(&buf, FormatJSON, page, false, false); err != nil {
		t.Fatalf("RenderTopic error: %v", err)
	}
	if !strings.Contains(buf.String(), `"record": []`) {
		t.Errorf("empty page JSON record must be [], got %q", buf.String())
	}
}

func TestNewTopicPage_EmptyHint(t *testing.T) {
	empty := fhl.STResponse{Status: "success", RecordCount: 0}
	page := NewTopicPage(empty, fhl.STQuery{Book: fhl.TopicTorreyZH, Keyword: "伯利恆"}, 10, 0, false)
	if !strings.Contains(page.Hint, "book=all") {
		t.Fatalf("hint = %q, want book=all guidance", page.Hint)
	}
	page = NewTopicPage(empty, fhl.STQuery{Book: fhl.TopicAll, Keyword: "Christmas"}, 10, 0, false)
	if !strings.Contains(page.Hint, "皆無此詞條") {
		t.Fatalf("hint = %q, want boundary guidance", page.Hint)
	}
	page = NewTopicPage(topicResponse(), fhl.STQuery{Book: fhl.TopicTorreyZH, Keyword: "信心"}, 10, 0, false)
	if page.Hint != "" {
		t.Fatalf("hint = %q, want empty when results exist", page.Hint)
	}
	var buf bytes.Buffer
	emptyPage := NewTopicPage(empty, fhl.STQuery{Book: fhl.TopicTorreyZH, Keyword: "伯利恆"}, 10, 0, false)
	if err := RenderTopic(&buf, FormatText, emptyPage, false, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "提示：") {
		t.Fatalf("text output missing hint: %q", buf.String())
	}
}
