package fhl

import (
	"strings"
	"testing"
)

func TestSCQuery_Validate(t *testing.T) {
	tests := []struct {
		name    string
		query   SCQuery
		wantErr bool
	}{
		{"valid whole chapter", SCQuery{Book: 1, Chapter: 1, Verse: 0}, false},
		{"valid specific verse", SCQuery{Book: 1, Chapter: 1, Verse: 10}, false},
		{"valid last book", SCQuery{Book: 66, Chapter: 22, Verse: 1}, false},
		{"book zero", SCQuery{Book: 0, Chapter: 1}, true},
		{"book 67", SCQuery{Book: 67, Chapter: 1}, true},
		{"chapter zero", SCQuery{Book: 1, Chapter: 0}, true},
		{"negative verse", SCQuery{Book: 1, Chapter: 1, Verse: -1}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.query.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSCQuery_URL(t *testing.T) {
	q := SCQuery{Book: 1, Chapter: 1, Verse: 10}
	u, err := q.URL()
	if err != nil {
		t.Fatalf("URL() error = %v", err)
	}
	params := u.Query()

	if got := params.Get("engs"); got != "Gen" {
		t.Errorf("engs = %q, want %q", got, "Gen")
	}
	if got := params.Get("chap"); got != "1" {
		t.Errorf("chap = %q, want %q", got, "1")
	}
	if got := params.Get("sec"); got != "10" {
		t.Errorf("sec = %q, want %q", got, "10")
	}
	if got := params.Get("gb"); got != "0" {
		t.Errorf("gb = %q, want %q (traditional)", got, "0")
	}
	if !strings.Contains(u.String(), "bible.fhl.net") {
		t.Errorf("URL host not FHL: %q", u.String())
	}
}

func TestSCQuery_URL_Simplified(t *testing.T) {
	q := SCQuery{Book: 40, Chapter: 1, Verse: 0, Simplified: true}
	u, err := q.URL()
	if err != nil {
		t.Fatalf("URL() error = %v", err)
	}
	if got := u.Query().Get("gb"); got != "1" {
		t.Errorf("gb = %q, want %q (simplified)", got, "1")
	}
	// book 40 = Matthew
	if got := u.Query().Get("engs"); got != "Matt" {
		t.Errorf("engs = %q, want %q", got, "Matt")
	}
}

func TestSCQuery_URL_Verse0(t *testing.T) {
	q := SCQuery{Book: 1, Chapter: 1, Verse: 0}
	u, err := q.URL()
	if err != nil {
		t.Fatalf("URL() error = %v", err)
	}
	if got := u.Query().Get("sec"); got != "0" {
		t.Errorf("sec = %q, want %q for whole chapter", got, "0")
	}
}

func TestValidateSCResponse_Success(t *testing.T) {
	resp := SCResponse{
		Status:      "success",
		RecordCount: 1,
		Records: []CommentaryRec{
			{Title: "創世記 1章", BookName: "信望愛站註釋", ComText: "..."},
		},
	}
	if err := ValidateSCResponse(resp); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateSCResponse_EmptyRecords(t *testing.T) {
	resp := SCResponse{Status: "success", RecordCount: 0, Records: []CommentaryRec{}}
	if err := ValidateSCResponse(resp); err != nil {
		t.Errorf("empty records should be valid: %v", err)
	}
}

func TestValidateSCResponse_BadStatus(t *testing.T) {
	resp := SCResponse{Status: "error", RecordCount: 0, Records: nil}
	if err := ValidateSCResponse(resp); err == nil {
		t.Error("want error for non-success status")
	}
}

func TestValidateSCResponse_CountMismatch(t *testing.T) {
	resp := SCResponse{
		Status:      "success",
		RecordCount: 2,
		Records: []CommentaryRec{
			{Title: "x", BookName: "y", ComText: "z"},
		},
	}
	if err := ValidateSCResponse(resp); err == nil {
		t.Error("want error when record_count mismatches len(record)")
	}
}

func TestValidateSCResponse_EmptyTitle(t *testing.T) {
	resp := SCResponse{
		Status:      "success",
		RecordCount: 1,
		Records:     []CommentaryRec{{Title: "", BookName: "y", ComText: "z"}},
	}
	if err := ValidateSCResponse(resp); err == nil {
		t.Error("want error for empty title")
	}
}

func TestValidateSCResponse_EmptyComText(t *testing.T) {
	resp := SCResponse{
		Status:      "success",
		RecordCount: 1,
		Records:     []CommentaryRec{{Title: "x", BookName: "y", ComText: ""}},
	}
	if err := ValidateSCResponse(resp); err == nil {
		t.Error("want error for empty com_text")
	}
}

func TestSCQuery_SourcesValidateAndURL(t *testing.T) {
	// Empty sources: no book parameter (regression: default behaviour).
	u, err := SCQuery{Book: 1, Chapter: 1, Verse: 2}.URL()
	if err != nil {
		t.Fatalf("URL: %v", err)
	}
	if _, ok := u.Query()["book"]; ok {
		t.Errorf("book param must be absent without sources: %s", u)
	}

	u, err = SCQuery{Book: 1, Chapter: 1, Verse: 2, Sources: []int{3, 4}}.URL()
	if err != nil {
		t.Fatalf("URL: %v", err)
	}
	if got := u.Query().Get("book"); got != "3,4" {
		t.Errorf("book = %q, want %q", got, "3,4")
	}

	for _, sources := range [][]int{{0}, {-1}, {4, 4}} {
		q := SCQuery{Book: 1, Chapter: 1, Sources: sources}
		if err := q.Validate(); err == nil {
			t.Errorf("sources %v: want validation error", sources)
		}
	}
}

func TestValidBookURLAndValidate(t *testing.T) {
	u, err := ValidBookURL(false)
	if err != nil {
		t.Fatalf("ValidBookURL: %v", err)
	}
	q := u.Query()
	if q.Get("validbook") != "1" || q.Get("gb") != "0" || len(q) != 2 {
		t.Errorf("unexpected validbook params %v", q)
	}

	resp := SCValidBookResponse{
		RecordCount: 7,
		Records: []CommentarySource{
			{ID: 1, Name: "CBOL加插註釋"}, {ID: 2, Name: "parsing 註釋"},
			{ID: 3, Name: "信望愛站註釋"}, {ID: 4, Name: "串珠"},
			{ID: 8, Name: "蔡茂堂牧師講道"}, {ID: 9, Name: "盧俊義牧師講道"},
			{ID: 10, Name: "康來昌牧師講道"},
		},
	}
	if err := ValidateSCValidBookResponse(resp); err != nil {
		t.Errorf("valid validbook response rejected: %v", err)
	}

	bad := resp
	bad.RecordCount = 6
	if err := ValidateSCValidBookResponse(bad); err == nil {
		t.Error("want error for record_count mismatch")
	}
	bad = resp
	bad.Status = "fail"
	if err := ValidateSCValidBookResponse(bad); err == nil {
		t.Error("want error for fail status")
	}
	bad = resp
	bad.Records = append([]CommentarySource{}, resp.Records...)
	bad.Records[0].Name = ""
	if err := ValidateSCValidBookResponse(bad); err == nil {
		t.Error("want error for empty name")
	}
}
