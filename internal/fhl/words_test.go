package fhl

import (
	"strings"
	"testing"
)

func TestQPQuery_Validate(t *testing.T) {
	tests := []struct {
		name    string
		query   QPQuery
		wantErr bool
	}{
		{"valid Gen 1:1", QPQuery{Book: 1, Chapter: 1, Verse: 1}, false},
		{"valid last book", QPQuery{Book: 66, Chapter: 22, Verse: 21}, false},
		{"valid NT", QPQuery{Book: 40, Chapter: 1, Verse: 1}, false},
		{"book zero", QPQuery{Book: 0, Chapter: 1, Verse: 1}, true},
		{"book 67", QPQuery{Book: 67, Chapter: 1, Verse: 1}, true},
		{"chapter zero", QPQuery{Book: 1, Chapter: 0, Verse: 1}, true},
		{"verse zero", QPQuery{Book: 1, Chapter: 1, Verse: 0}, true},
		{"negative verse", QPQuery{Book: 1, Chapter: 1, Verse: -1}, true},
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

func TestQPQuery_URL_Params(t *testing.T) {
	q := QPQuery{Book: 1, Chapter: 1, Verse: 10}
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

func TestQPQuery_URL_Matt(t *testing.T) {
	q := QPQuery{Book: 40, Chapter: 1, Verse: 1}
	u, err := q.URL()
	if err != nil {
		t.Fatalf("URL() error = %v", err)
	}
	if got := u.Query().Get("engs"); got != "Matt" {
		t.Errorf("engs for Matthew = %q, want %q", got, "Matt")
	}
}

func TestQPQuery_URL_Simplified(t *testing.T) {
	q := QPQuery{Book: 1, Chapter: 1, Verse: 1, Simplified: true}
	u, err := q.URL()
	if err != nil {
		t.Fatalf("URL() error = %v", err)
	}
	if got := u.Query().Get("gb"); got != "1" {
		t.Errorf("gb = %q, want %q (simplified)", got, "1")
	}
}

func TestValidateQPResponse_Success(t *testing.T) {
	resp := QPResponse{
		Status:      "success",
		RecordCount: 2,
		Records: []WordRec{
			{WordIndex: 0, Word: "וַיִּקְרָא אֱלֹהִים", Explain: "直譯"},
			{WordIndex: 1, Word: "וַיִּקְרָא", StrongNum: "07121", Explain: "喊叫"},
		},
	}
	if err := ValidateQPResponse(resp); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateQPResponse_EmptyRecords(t *testing.T) {
	resp := QPResponse{Status: "success", RecordCount: 0, Records: []WordRec{}}
	if err := ValidateQPResponse(resp); err != nil {
		t.Errorf("empty records should be valid: %v", err)
	}
}

func TestValidateQPResponse_BadStatus(t *testing.T) {
	resp := QPResponse{Status: "Fail:engs error!", RecordCount: 0, Records: nil}
	if err := ValidateQPResponse(resp); err == nil {
		t.Error("want error for non-success status")
	}
}

func TestValidateQPResponse_CountMismatch(t *testing.T) {
	resp := QPResponse{
		Status:      "success",
		RecordCount: 5,
		Records:     []WordRec{{Word: "test"}},
	}
	if err := ValidateQPResponse(resp); err == nil {
		t.Error("want error when record_count mismatches len(record)")
	}
}

func TestValidateQPResponse_EmptyWord(t *testing.T) {
	resp := QPResponse{
		Status:      "success",
		RecordCount: 1,
		Records:     []WordRec{{WordIndex: 1, Word: ""}},
	}
	if err := ValidateQPResponse(resp); err == nil {
		t.Error("want error for empty word field")
	}
}
