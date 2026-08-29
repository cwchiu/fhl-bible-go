package fhl

import (
	"errors"
	"net/url"
	"strconv"
	"testing"
)

func TestQBQueryValidate(t *testing.T) {
	tests := []struct {
		name    string
		query   QBQuery
		wantErr error
	}{
		{"valid minimal", QBQuery{Book: 1, Chapter: 1, Version: "nstrunv"}, nil},
		{"valid book 66", QBQuery{Book: 66, Chapter: 22, Version: "unv"}, nil},
		{"valid with verse range", QBQuery{Book: 1, Chapter: 1, Verse: "1-5", Version: "nstrunv"}, nil},
		{"valid with verse list", QBQuery{Book: 1, Chapter: 1, Verse: "1,5,6", Version: "nstrunv"}, nil},
		{"valid combined", QBQuery{Book: 1, Chapter: 1, Verse: "1-2,5,8-3", Version: "nstrunv"}, nil},
		{"book zero", QBQuery{Book: 0, Chapter: 1, Version: "nstrunv"}, ErrInvalidQuery},
		{"book 67", QBQuery{Book: 67, Chapter: 1, Version: "nstrunv"}, ErrInvalidQuery},
		{"chapter zero", QBQuery{Book: 1, Chapter: 0, Version: "nstrunv"}, ErrInvalidQuery},
		{"empty version", QBQuery{Book: 1, Chapter: 1, Version: ""}, ErrInvalidQuery},
		{"version leading space", QBQuery{Book: 1, Chapter: 1, Version: " nstrunv"}, ErrInvalidQuery},
		{"verse zero", QBQuery{Book: 1, Chapter: 1, Verse: "0", Version: "nstrunv"}, ErrInvalidQuery},
		{"verse empty term", QBQuery{Book: 1, Chapter: 1, Verse: "1,", Version: "nstrunv"}, ErrInvalidQuery},
		{"verse triple hyphen", QBQuery{Book: 1, Chapter: 1, Verse: "1--2", Version: "nstrunv"}, ErrInvalidQuery},
		{"verse non-digit", QBQuery{Book: 1, Chapter: 1, Verse: "1a", Version: "nstrunv"}, ErrInvalidQuery},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.query.Validate()
			if tc.wantErr == nil && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("want %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestQBQueryURL_Params(t *testing.T) {
	q := QBQuery{Book: 1, Chapter: 2, Verse: "3", Version: "nstrunv", Strong: true, Simplified: false}
	u, err := q.URL()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	params, _ := url.ParseQuery(u.RawQuery)
	cases := []struct{ key, want string }{
		{"bid", "1"},
		{"chap", "2"},
		{"sec", "3"},
		{"version", "nstrunv"},
		{"strong", "1"},
		{"gb", "0"},
	}
	for _, c := range cases {
		if got := params.Get(c.key); got != c.want {
			t.Errorf("param %q: want %q, got %q", c.key, c.want, got)
		}
	}
}

func TestQBQueryURL_NoVerseParam(t *testing.T) {
	q := QBQuery{Book: 1, Chapter: 1, Version: "nstrunv"}
	u, err := q.URL()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	params, _ := url.ParseQuery(u.RawQuery)
	if params.Has("sec") {
		t.Errorf("want no sec param when Verse is empty, got %q", params.Get("sec"))
	}
}

func TestResolveAPIVersion(t *testing.T) {
	tests := []struct {
		version string
		book    int
		want    string
	}{
		// org alias: OT books (1-39) use bhs
		{"org", 1, "bhs"},
		{"org", 39, "bhs"},
		// org alias: NT books (40-66) use interubs4
		{"org", 40, "interubs4"},
		{"org", 66, "interubs4"},
		// non-alias versions pass through unchanged
		{"unv", 1, "unv"},
		{"nstrunv", 43, "nstrunv"},
		{"kjv", 66, "kjv"},
	}
	for _, tc := range tests {
		t.Run(tc.version+"/"+strconv.Itoa(tc.book), func(t *testing.T) {
			if got := resolveAPIVersion(tc.version, tc.book); got != tc.want {
				t.Errorf("resolveAPIVersion(%q, %d) = %q, want %q", tc.version, tc.book, got, tc.want)
			}
		})
	}
}

func TestQBQueryURL_OrgAlias_OT(t *testing.T) {
	q := QBQuery{Book: 1, Chapter: 1, Version: "org"}
	u, err := q.URL()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	params, _ := url.ParseQuery(u.RawQuery)
	if got := params.Get("version"); got != "bhs" {
		t.Errorf("org OT: want version=bhs, got %q", got)
	}
}

func TestQBQueryURL_OrgAlias_NT(t *testing.T) {
	q := QBQuery{Book: 40, Chapter: 1, Version: "org"}
	u, err := q.URL()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	params, _ := url.ParseQuery(u.RawQuery)
	if got := params.Get("version"); got != "interubs4" {
		t.Errorf("org NT: want version=interubs4, got %q", got)
	}
}

func TestValidateVerseExpression(t *testing.T) {
	tests := []struct {
		expr    string
		wantErr bool
	}{
		{"", false},
		{"1", false},
		{"1-5", false},
		{"1,5,6", false},
		{"1-2,5,8-3", false},
		{"0", true},
		{" 1", true},
		{"1,", true},
		{"1--2", true},
		{"1a", true},
		{",1", true},
	}
	for _, tc := range tests {
		t.Run(tc.expr, func(t *testing.T) {
			err := ValidateVerseExpression(tc.expr)
			if tc.wantErr && err == nil {
				t.Errorf("want error for %q, got nil", tc.expr)
			}
			if !tc.wantErr && err != nil {
				t.Errorf("unexpected error for %q: %v", tc.expr, err)
			}
		})
	}
}

func TestValidateQBResponse(t *testing.T) {
	query := QBQuery{Book: 1, Chapter: 1, Version: "nstrunv"}
	vName := "\u65b0\u6a19\u6e96\u4fee\u8a02\u7248"
	prev := &Reference{Book: 1, Chinese: "\u5275", English: "Gen", Chapter: 1, Verse: 1}
	next := &Reference{Book: 1, Chinese: "\u5275", English: "Gen", Chapter: 1, Verse: 2}
	verse := Verse{Book: 1, English: "Gen", Chinese: "\u5275", Chapter: 1, Verse: 1, BibleText: "\u8d77\u521d\uff0c\u795e\u5275\u9020\u5929\u5730\u3002"}

	valid := QBResponse{
		Status: "success", RecordCount: 1, Version: "nstrunv",
		VersionName: &vName, Records: []Verse{verse}, Previous: prev, Next: next,
	}

	tests := []struct {
		name     string
		response QBResponse
		wantErr  error
	}{
		{"valid", valid, nil},
		{"nil v_name ok", func() QBResponse { r := valid; r.VersionName = nil; return r }(), nil},
		{"empty records ok", QBResponse{Status: "success", RecordCount: 0, Version: "nstrunv"}, nil},
		{"wrong status", func() QBResponse { r := valid; r.Status = "error"; return r }(), ErrAPIStatus},
		{"count mismatch", func() QBResponse { r := valid; r.RecordCount = 2; return r }(), ErrInvalidResponse},
		{"empty version", func() QBResponse { r := valid; r.Version = ""; return r }(), ErrInvalidResponse},
		{"empty bible_text", func() QBResponse {
			r := valid
			v := verse
			v.BibleText = ""
			r.Records = []Verse{v}
			return r
		}(), ErrInvalidResponse},
		{"wrong book in record", func() QBResponse {
			r := valid
			v := verse
			v.Book = 2
			r.Records = []Verse{v}
			return r
		}(), ErrInvalidResponse},
		{"wrong chapter in record", func() QBResponse {
			r := valid
			v := verse
			v.Chapter = 2
			r.Records = []Verse{v}
			return r
		}(), ErrInvalidResponse},
		{"invalid prev", func() QBResponse {
			r := valid
			bad := *prev
			bad.Book = 0
			r.Previous = &bad
			return r
		}(), ErrInvalidResponse},
		{"invalid next", func() QBResponse {
			r := valid
			bad := *next
			bad.Chinese = ""
			r.Next = &bad
			return r
		}(), ErrInvalidResponse},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateQBResponse(tc.response, query)
			if tc.wantErr == nil && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("want %v, got %v", tc.wantErr, err)
			}
		})
	}
}
