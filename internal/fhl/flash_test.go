package fhl

import (
	"errors"
	"testing"
)

const flashFixtureNT = `<html><head><title>原文單字表系統</title></head><body><a href="flash.html">回單字表首頁</a><br/><br/><div class="orig">ὁ ἡ τό 視情況翻譯，有時可譯成「這個」、「那個」等 &nbsp;&nbsp;&nbsp;&nbsp;出現 20067 次</div>
<div class="orig">καί 並且、然後、和 &nbsp;&nbsp;&nbsp;&nbsp;出現 9082 次</div>
<div class="orig">αὐτός 他 &nbsp;&nbsp;&nbsp;&nbsp;出現 5667 次</div>
</body></html>`

const flashFixtureOT = `<div class="orig">אֵת 不必翻譯 &nbsp;&nbsp;&nbsp;&nbsp;出現 11679 次</div>
<div class="orig">יהוה 雅威，尊稱「上主」 &nbsp;&nbsp;&nbsp;&nbsp;出現 6821 次</div>`

func TestParseDictTopHTML(t *testing.T) {
	resp, err := ParseDictTopHTML([]byte(flashFixtureNT), DictTopQuery{Testament: DictNT, Top: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Entries) != 3 {
		t.Fatalf("entries = %d, want 3", len(resp.Entries))
	}
	first := resp.Entries[0]
	if first.Rank != 1 || first.Word != "ὁ ἡ τό" || first.Count != 20067 || first.Gloss == "" {
		t.Errorf("first = %+v", first)
	}
	if resp.Entries[1].Word != "καί" || resp.Entries[1].Gloss != "並且、然後、和" {
		t.Errorf("second = %+v", resp.Entries[1])
	}

	resp, err = ParseDictTopHTML([]byte(flashFixtureOT), DictTopQuery{Testament: DictOT, Top: 2})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Entries[0].Word != "אֵת" || resp.Entries[0].Count != 11679 {
		t.Errorf("ot first = %+v", resp.Entries[0])
	}
}

func TestParseDictTopHTML_EmptyPageIsError(t *testing.T) {
	_, err := ParseDictTopHTML([]byte(`<html><body></body></html>`), DictTopQuery{Testament: DictNT, Top: 2000})
	if !errors.Is(err, ErrInvalidFlashResponse) {
		t.Fatalf("err = %v, want ErrInvalidFlashResponse", err)
	}
}

func TestDictTopQuery_Validate(t *testing.T) {
	for _, top := range []int{0, -1, 1001, 2000} {
		q := DictTopQuery{Testament: DictNT, Top: top}
		if err := q.Validate(); !errors.Is(err, ErrInvalidDictTopQuery) {
			t.Errorf("top %d: err = %v, want ErrInvalidDictTopQuery", top, err)
		}
	}
	if err := (DictTopQuery{Testament: DictOT, Top: 1000}).Validate(); err != nil {
		t.Errorf("top 1000 ot: %v", err)
	}
	u, err := (DictTopQuery{Testament: DictOT, Top: 5}).URL()
	if err != nil {
		t.Fatal(err)
	}
	want := "https://bible.fhl.net/new/flash.php?graph=2&num=5&version=1"
	if u != want {
		t.Errorf("url = %q, want %q", u, want)
	}
}
