package fhl

import (
	"errors"
	"strings"
	"testing"
)

func TestParseApostolicFathersBook(t *testing.T) {
	if len(ApostolicFathersBooks) != 17 {
		t.Fatalf("want 17 works, got %d", len(ApostolicFathersBooks))
	}
	for _, name := range []string{"革利免一書", "1 Clem."} {
		book, ok := ParseApostolicFathersBook(name)
		if !ok || book.ID != 201 {
			t.Errorf("ParseApostolicFathersBook(%q) = %+v, %v", name, book, ok)
		}
	}
	// Ignatius letters are separate works; Didache is 212.
	book, ok := ParseApostolicFathersBook("十二使徒遺訓")
	if !ok || book.ID != 212 || book.Engs != "Did." {
		t.Errorf("Didache = %+v, %v", book, ok)
	}
	if _, ok := ParseApostolicFathersBook("伊格那丟書信"); ok {
		t.Error("merged Ignatius name must not resolve")
	}
}

func TestQAFQuery_URL(t *testing.T) {
	u, err := QAFQuery{BookID: 201, Chapter: 1, Verse: "1", Simplified: true}.URL()
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("chineses") != "革利免一書" || q.Get("chap") != "1" || q.Get("sec") != "1" || q.Get("gb") != "1" {
		t.Errorf("unexpected query: %s", u.RawQuery)
	}
	if q.Has("bid") || q.Has("version") {
		t.Errorf("bid/version must not be sent: %s", u.RawQuery)
	}
	if err := (QAFQuery{BookID: 101, Chapter: 1}).Validate(); !errors.Is(err, ErrInvalidApostolicFathersQuery) {
		t.Errorf("want ErrInvalidApostolicFathersQuery, got %v", err)
	}
	if err := (QAFQuery{BookID: 201, Chapter: 1, Verse: "5-1"}).Validate(); err == nil {
		t.Error("descending verse range must fail")
	}
}

func TestSEAFQuery_URLAndValidate(t *testing.T) {
	u, err := SEAFQuery{Query: "敬畏", RangeFrom: 201, RangeTo: 202, Limit: 2}.URL()
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("range_bid") != "201" || q.Get("range_eid") != "202" || q.Get("RANGE") != "3" {
		t.Errorf("unexpected query: %s", u.RawQuery)
	}
	if err := (SEAFQuery{Query: "敬畏", RangeFrom: 202, RangeTo: 201}).Validate(); err == nil {
		t.Error("from > to must fail")
	}
}

func TestValidateSEAFResponse_IntroRecord(t *testing.T) {
	resp := SEAFResponse{Status: "success", RecordCount: 2, Records: []SearchRec{
		{ID: 0, Chinese: "黑馬牧人書", English: "Herm.", Chapter: 0, Verse: 0, BibleText: "導論"},
		{ID: 1136, Chinese: "黑馬牧人書", English: "Herm.", Chapter: 13, Verse: 1, BibleText: "內文"},
	}}
	if err := ValidateSEAFResponse(resp, SEAFQuery{Query: "敬畏"}); err != nil {
		t.Errorf("intro record must be valid: %v", err)
	}
	resp.Records[0].Verse = 1 // partial zero
	if err := ValidateSEAFResponse(resp, SEAFQuery{Query: "敬畏"}); err == nil {
		t.Error("partial-zero reference must fail")
	}
}

func TestCleanAFText(t *testing.T) {
	got := cleanAFText("\ufeff<h4><i>第三異像（五）</i><br/>內文")
	if strings.Contains(got, "<") || strings.Contains(got, "\ufeff") {
		t.Errorf("cleanAFText = %q", got)
	}
}
