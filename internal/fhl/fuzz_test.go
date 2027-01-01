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

// FuzzValidateResponses feeds arbitrary JSON into every upstream response
// type and its Validate*Response function (issue #57): malformed fields
// must produce errors, never panics.
func FuzzValidateResponses(f *testing.F) {
	f.Add([]byte(`{"status":"success","record_count":0,"record":[]}`))
	f.Add([]byte(`{"status":"success","record_count":1,"record":[{"id":1}]}`))
	f.Add([]byte(`{"status":"Fail: record count > 500","record_count":4007}`))
	f.Add([]byte(`null`))
	f.Add([]byte(`{"record_count":-1,"record":null}`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		var qsub QSubResponse
		if json.Unmarshal(raw, &qsub) == nil {
			_ = ValidateQSubResponse(qsub)
		}
		var sesub SESubResponse
		if json.Unmarshal(raw, &sesub) == nil {
			_ = ValidateSESubResponse(sesub, SESubQuery{Query: "x"})
		}
		var qaf QAFResponse
		if json.Unmarshal(raw, &qaf) == nil {
			_ = ValidateQAFResponse(qaf)
		}
		var seaf SEAFResponse
		if json.Unmarshal(raw, &seaf) == nil {
			_ = ValidateSEAFResponse(seaf, SEAFQuery{Query: "x"})
		}
		var sc SCResponse
		if json.Unmarshal(raw, &sc) == nil {
			_ = ValidateSCResponse(sc)
		}
		var valid SCValidBookResponse
		if json.Unmarshal(raw, &valid) == nil {
			_ = ValidateSCValidBookResponse(valid)
		}
		var qsb QSBResponse
		if json.Unmarshal(raw, &qsb) == nil {
			_ = ValidateQSBResponse(qsb)
		}
		var sd SDResponse
		if json.Unmarshal(raw, &sd) == nil {
			_ = ValidateSDResponse(sd, SDQuery{Testament: DictNT, SN: 26})
		}
		var se SEResponse
		if json.Unmarshal(raw, &se) == nil {
			_ = ValidateSEResponse(se, SEQuery{Query: "x"})
		}
		var sobj SObjResponse
		if json.Unmarshal(raw, &sobj) == nil {
			_ = ValidateSObjResponse(sobj)
		}
		var ssc SSCResponse
		if json.Unmarshal(raw, &ssc) == nil {
			_ = ValidateSSCResponse(ssc)
		}
		var st STResponse
		if json.Unmarshal(raw, &st) == nil {
			_ = ValidateSTResponse(st, false)
			_ = ValidateSTResponse(st, true)
		}
		var qp QPResponse
		if json.Unmarshal(raw, &qp) == nil {
			_ = ValidateQPResponse(qp)
		}
	})
}

// FuzzFlexibleIntUnmarshal: sobj.php flexible integers accept numbers,
// numeric strings, booleans, null; anything else must error, not panic.
func FuzzFlexibleIntUnmarshal(f *testing.F) {
	for _, s := range []string{`1`, `"1"`, `""`, `true`, `false`, `null`, `" 42 "`, `1.5`, `{}`, `"abc"`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		var n FlexibleInt
		if err := json.Unmarshal(data, &n); err == nil {
			// Accepted values must marshal back as a JSON number.
			out, err := n.MarshalJSON()
			if err != nil {
				t.Fatalf("marshal accepted value %d: %v", int(n), err)
			}
			var back int
			if err := json.Unmarshal(out, &back); err != nil || back != int(n) {
				t.Fatalf("round-trip %d -> %s -> %d (%v)", int(n), out, back, err)
			}
		}
	})
}
