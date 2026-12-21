package fhl

import (
	"errors"
	"strings"
	"testing"
)

func TestParseBook(t *testing.T) {
	for _, name := range []string{"8", "得", "Ruth", "ruth"} {
		book, ok := ParseBook(name)
		if !ok || book.ID != 8 || book.Engs != "Ruth" {
			t.Errorf("ParseBook(%q) = %+v, %v; want Ruth ID 8", name, book, ok)
		}
	}
	for _, name := range []string{"1", "創", "Genesis", "Gen", "gen"} {
		book, ok := ParseBook(name)
		if !ok || book.ID != 1 || book.Engs != "Gen" {
			t.Errorf("ParseBook(%q) = %+v, %v; want Genesis ID 1", name, book, ok)
		}
	}
	// Every book must resolve by ID, Chinese abbreviation, English name,
	// and FHL abbreviation.
	for _, want := range AllBooks {
		for _, name := range []string{want.Chinese, want.English, want.Engs} {
			if book, ok := ParseBook(name); !ok || book != want {
				t.Errorf("ParseBook(%q) = %+v, %v; want %+v", name, book, ok, want)
			}
		}
	}
	for _, name := range []string{"", "0", "67", "-1", "路得記", "Ruthh"} {
		if _, ok := ParseBook(name); ok {
			t.Errorf("ParseBook(%q) must not resolve", name)
		}
	}
}

func TestSObjQuery_URL(t *testing.T) {
	u, err := SObjQuery{Book: 8, Chapter: 1, Verse: "2"}.URL()
	if err != nil {
		t.Fatalf("URL error: %v", err)
	}
	if got := u.String(); got != "https://bible.fhl.net/json/sobj.php?chap=1&engs=Ruth&sec=2" {
		t.Errorf("unexpected URL %q", got)
	}

	// Whole chapter omits sec.
	u, err = SObjQuery{Book: 1, Chapter: 2}.URL()
	if err != nil {
		t.Fatalf("URL error: %v", err)
	}
	if strings.Contains(u.String(), "sec=") || !strings.Contains(u.String(), "engs=Gen") {
		t.Errorf("whole-chapter URL must omit sec, got %q", u.String())
	}
}

func TestSObjQuery_Validate(t *testing.T) {
	for _, verse := range []string{"", "2", "1-3", "1,2", "1-3,5"} {
		if err := (SObjQuery{Book: 8, Chapter: 1, Verse: verse}).Validate(); err != nil {
			t.Errorf("verse %q must be valid: %v", verse, err)
		}
	}
	invalid := []SObjQuery{
		{Book: 0, Chapter: 1},
		{Book: 67, Chapter: 1},
		{Book: 8, Chapter: 0},
		{Book: 8, Chapter: 1, Verse: "0"},
		{Book: 8, Chapter: 1, Verse: "3-1"},
		{Book: 8, Chapter: 1, Verse: "1,,2"},
		{Book: 8, Chapter: 1, Verse: "1-2-3"},
		{Book: 8, Chapter: 1, Verse: " 2"},
		{Book: 8, Chapter: 1, Verse: "a"},
	}
	for _, q := range invalid {
		if err := q.Validate(); !errors.Is(err, ErrInvalidPlacesQuery) {
			t.Errorf("query %+v: want ErrInvalidPlacesQuery, got %v", q, err)
		}
	}
}

func TestValidateSObjResponse(t *testing.T) {
	if err := ValidateSObjResponse(SObjResponse{RecordCount: 0}); err != nil {
		t.Errorf("empty result must be valid: %v", err)
	}
	if err := ValidateSObjResponse(SObjResponse{Status: "success", RecordCount: 1,
		Records: []PlaceRec{{ID: 1}}}); err != nil {
		t.Errorf("valid response rejected: %v", err)
	}
	if err := ValidateSObjResponse(SObjResponse{Status: "fail"}); !errors.Is(err, ErrAPIStatus) {
		t.Errorf("want ErrAPIStatus, got %v", err)
	}
	if err := ValidateSObjResponse(SObjResponse{RecordCount: 2,
		Records: []PlaceRec{{ID: 1}}}); !errors.Is(err, ErrInvalidSObjResponse) {
		t.Errorf("want ErrInvalidSObjResponse, got %v", err)
	}
}
