package fhl

import (
	"errors"
	"strings"
	"testing"
)

func TestSDQuery_Validate(t *testing.T) {
	tests := []struct {
		name  string
		query SDQuery
		ok    bool
	}{
		{"nt valid", SDQuery{Testament: DictNT, SN: 26}, true},
		{"ot valid", SDQuery{Testament: DictOT, SN: 7225}, true},
		{"sn zero", SDQuery{Testament: DictNT, SN: 0}, false},
		{"sn negative", SDQuery{Testament: DictNT, SN: -1}, false},
		{"testament invalid", SDQuery{Testament: 2, SN: 26}, false},
		{"testament negative", SDQuery{Testament: -1, SN: 26}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.query.Validate()
			if tt.ok && err != nil {
				t.Errorf("want valid, got %v", err)
			}
			if !tt.ok && !errors.Is(err, ErrInvalidDictQuery) {
				t.Errorf("want ErrInvalidDictQuery, got %v", err)
			}
		})
	}
}

func TestSDQuery_URL(t *testing.T) {
	u, err := SDQuery{Testament: DictNT, SN: 26}.URL()
	if err != nil {
		t.Fatalf("URL: %v", err)
	}
	if u.Scheme != "https" || u.Host != "bible.fhl.net" || u.Path != "/json/sd.php" {
		t.Errorf("unexpected endpoint %s", u)
	}
	q := u.Query()
	if q.Get("N") != "0" || q.Get("k") != "26" || q.Get("gb") != "0" {
		t.Errorf("unexpected params %v", q)
	}

	u, err = SDQuery{Testament: DictOT, SN: 7225, Simplified: true}.URL()
	if err != nil {
		t.Fatalf("URL: %v", err)
	}
	q = u.Query()
	if q.Get("N") != "1" || q.Get("k") != "7225" || q.Get("gb") != "1" {
		t.Errorf("unexpected params %v", q)
	}

	if _, err := (SDQuery{Testament: DictNT, SN: 0}).URL(); err == nil {
		t.Error("want error for sn=0")
	}
}

func validSDResponse() SDResponse {
	return SDResponse{
		Status:      "success",
		RecordCount: 1,
		Records: []DictRec{{
			SN:       "00026",
			DicText:  "26 agape {ag-ah'-pay}\r\n\r\n源自 SNG00025",
			EDicText: "26 agape {ag-ah'-pay}\n\nfrom 25",
			DicType:  DictNT,
			Original: "ἀγάπη",
			SameWords: []SameWord{
				{Word: "ἀγαπάω", CSN: "00025", CCount: "143", Explain: "愛"},
			},
		}},
	}
}

func TestValidateSDResponse(t *testing.T) {
	query := SDQuery{Testament: DictNT, SN: 26}
	if err := ValidateSDResponse(validSDResponse(), query); err != nil {
		t.Errorf("valid response rejected: %v", err)
	}

	// Not found is valid.
	empty := SDResponse{Status: "success", RecordCount: 0}
	if err := ValidateSDResponse(empty, query); err != nil {
		t.Errorf("empty response rejected: %v", err)
	}

	bad := validSDResponse()
	bad.Status = "fail"
	if err := ValidateSDResponse(bad, query); !errors.Is(err, ErrAPIStatus) {
		t.Errorf("want ErrAPIStatus, got %v", err)
	}

	bad = validSDResponse()
	bad.RecordCount = 2
	if err := ValidateSDResponse(bad, query); !errors.Is(err, ErrInvalidSDResponse) {
		t.Errorf("want ErrInvalidSDResponse for count mismatch, got %v", err)
	}

	bad = validSDResponse()
	bad.Records[0].DicType = DictOT
	if err := ValidateSDResponse(bad, query); err == nil ||
		!strings.Contains(err.Error(), "does not match query testament") {
		t.Errorf("want dic_type mismatch error, got %v", err)
	}

	bad = validSDResponse()
	bad.Records[0].DicText = ""
	bad.Records[0].EDicText = ""
	if err := ValidateSDResponse(bad, query); !errors.Is(err, ErrInvalidSDResponse) {
		t.Errorf("want ErrInvalidSDResponse for empty texts, got %v", err)
	}

	bad = validSDResponse()
	bad.Records[0].SameWords[0].CSN = ""
	if err := ValidateSDResponse(bad, query); !errors.Is(err, ErrInvalidSDResponse) {
		t.Errorf("want ErrInvalidSDResponse for empty csn, got %v", err)
	}
}

func TestParseStrongRef(t *testing.T) {
	for _, tc := range []struct {
		ref       string
		testament int
		sn        int
		prefixed  bool
		wantErr   bool
	}{
		{"G26", DictNT, 26, true, false},
		{"h7225", DictOT, 7225, true, false},
		{"26", DictNT, 26, false, false},
		{"", 0, 0, false, true},
		{"G", 0, 0, false, true},
		{"G0", 0, 0, false, true},
		{"X26", 0, 0, false, true},
		{"G026", 0, 0, false, true},
		{"-26", 0, 0, false, true},
	} {
		testament, sn, prefixed, err := ParseStrongRef(tc.ref)
		if tc.wantErr {
			if err == nil {
				t.Errorf("ParseStrongRef(%q): want error", tc.ref)
			}
			continue
		}
		if err != nil || testament != tc.testament || sn != tc.sn || prefixed != tc.prefixed {
			t.Errorf("ParseStrongRef(%q) = %d,%d,%v,%v; want %d,%d,%v",
				tc.ref, testament, sn, prefixed, err, tc.testament, tc.sn, tc.prefixed)
		}
	}
}
