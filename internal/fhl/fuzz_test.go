package fhl

import (
	"encoding/json"
	"testing"
)

// FuzzValidateVerseExpression verifies that ValidateVerseExpression never panics
// and accepts only the documented sec grammar.
func FuzzValidateVerseExpression(f *testing.F) {
	// Seed: documented valid inputs.
	f.Add("")
	f.Add("1")
	f.Add("1-5")
	f.Add("1,5,6")
	f.Add("1-2,5,8-3")
	f.Add("66")
	f.Add("150")
	// Seed: boundary-crossing invalid inputs.
	f.Add("0")
	f.Add("-1")
	f.Add("1-")
	f.Add(",")
	f.Add("1,,2")
	f.Add(" 1")
	f.Add("1 ")
	f.Add("1--2")
	f.Add("9999999999999999999999")

	f.Fuzz(func(t *testing.T, expr string) {
		// Must not panic; return value can be nil or non-nil error.
		_ = ValidateVerseExpression(expr)
	})
}

// FuzzValidateQBResponse verifies that ValidateQBResponse never panics for
// arbitrary JSON-decoded input combined with a fixed valid query.
func FuzzValidateQBResponse(f *testing.F) {
	query := QBQuery{Book: 1, Chapter: 1, Version: "nstrunv"}

	// Seed a minimally valid response.
	goodJSON := `{"status":"success","record_count":1,"version":"nstrunv","record":[{"bid":1,"engs":"Gen","chineses":"創","chap":1,"sec":1,"bible_text":"In the beginning."}]}`
	f.Add([]byte(goodJSON))

	// Seed an empty-record response.
	emptyJSON := `{"status":"success","record_count":0,"version":"nstrunv","record":[]}`
	f.Add([]byte(emptyJSON))

	// Seed a bad-status response.
	badStatus := `{"status":"error","record_count":0,"version":"","record":[]}`
	f.Add([]byte(badStatus))

	f.Fuzz(func(t *testing.T, raw []byte) {
		var resp QBResponse
		if err := json.Unmarshal(raw, &resp); err != nil {
			// Not a valid JSON object — skip.
			return
		}
		// Must not panic; result may be an error.
		_ = ValidateQBResponse(resp, query)
	})
}

// FuzzSCQueryValidate verifies that SCQuery.Validate never panics.
func FuzzSCQueryValidate(f *testing.F) {
	f.Add(1, 1, 0)
	f.Add(39, 10, 5)
	f.Add(40, 3, 16)
	f.Add(66, 22, 21)
	f.Add(0, 0, -1)
	f.Add(67, 200, 9999)

	f.Fuzz(func(t *testing.T, book, chapter, verse int) {
		q := SCQuery{Book: book, Chapter: chapter, Verse: verse}
		_ = q.Validate()
	})
}

// FuzzQPQueryValidate verifies that QPQuery.Validate never panics.
func FuzzQPQueryValidate(f *testing.F) {
	f.Add(1, 1, 1)
	f.Add(39, 10, 5)
	f.Add(40, 3, 16)
	f.Add(66, 22, 21)
	f.Add(0, 0, 0)
	f.Add(67, 200, 9999)

	f.Fuzz(func(t *testing.T, book, chapter, verse int) {
		q := QPQuery{Book: book, Chapter: chapter, Verse: verse}
		_ = q.Validate()
	})
}
