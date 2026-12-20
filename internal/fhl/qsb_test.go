package fhl

import (
	"errors"
	"strings"
	"testing"
)

func TestQSBQuery_ValidateAndURL(t *testing.T) {
	q := QSBQuery{Ref: "約 3:16", Version: "unv"}
	u, err := q.URL()
	if err != nil {
		t.Fatalf("URL error: %v", err)
	}
	if u.Query().Get("qstr") != "約 3:16" || u.Query().Get("version") != "unv" {
		t.Errorf("unexpected params: %v", u.Query())
	}
	if u.Query().Has("gb") || u.Query().Has("strong") {
		t.Errorf("qsb must not send gb/strong: %v", u.Query())
	}
	for _, bad := range []QSBQuery{{Ref: "", Version: "unv"}, {Ref: "  ", Version: "unv"}, {Ref: "約 3:16", Version: ""}, {Ref: "約 3:16", Version: " unv"}} {
		if err := bad.Validate(); !errors.Is(err, ErrInvalidQSBQuery) {
			t.Errorf("want ErrInvalidQSBQuery for %+v, got %v", bad, err)
		}
	}
}

func TestValidateQSBResponse(t *testing.T) {
	ok := QSBResponse{Status: "success", RecordCount: 1, Records: []Verse{
		{English: "John", Chinese: "約", Chapter: 3, Verse: 16, BibleText: "神愛世人"},
	}}
	if err := ValidateQSBResponse(ok); err != nil {
		t.Errorf("valid response rejected: %v", err)
	}
	empty := QSBResponse{Status: "success", RecordCount: 0}
	if err := ValidateQSBResponse(empty); err != nil {
		t.Errorf("empty response rejected: %v", err)
	}
	for _, bad := range []QSBResponse{
		{Status: "Fail", RecordCount: 0},
		{Status: "success", RecordCount: 2, Records: ok.Records},
		{Status: "success", RecordCount: 1, Records: []Verse{{English: "John", Chinese: "約", Chapter: 0, Verse: 16, BibleText: "x"}}},
		{Status: "success", RecordCount: 1, Records: []Verse{{English: "John", Chinese: "約", Chapter: 3, Verse: 16}}},
	} {
		if err := ValidateQSBResponse(bad); err == nil {
			t.Errorf("want error for %+v", bad)
		}
	}
	if !strings.Contains(ErrInvalidQSBResponse.Error(), "qsb") {
		t.Error("sentinel should mention qsb")
	}
}
