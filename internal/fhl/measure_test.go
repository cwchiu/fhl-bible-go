package fhl

import (
	"math"
	"testing"
)

func conversionValue(t *testing.T, r MeasureResult, unit string) float64 {
	t.Helper()
	for _, c := range r.Conversions {
		if c.Unit == unit {
			return c.Value
		}
	}
	t.Fatalf("unit %q not in conversions %+v", unit, r.Conversions)
	return 0
}

func TestConvertMeasureDenariusToMina(t *testing.T) {
	// 二十兩銀子：200 denarius = 2 mina （一錠銀子）.
	r, err := ConvertMeasure("nt-money", "denarius", 200)
	if err != nil {
		t.Fatal(err)
	}
	if got := conversionValue(t, r, "mina"); math.Abs(got-2) > 1e-9 {
		t.Errorf("200 denarius = %v mina, want 2", got)
	}
	if got := conversionValue(t, r, "denarius"); got != 200 {
		t.Errorf("denarius echo = %v, want 200", got)
	}
	if len(r.SourceRefs) != 1 || r.SourceRefs[0] != "可 12:42" {
		t.Errorf("source refs = %v", r.SourceRefs)
	}
}

func TestConvertMeasureTalentWeight(t *testing.T) {
	r, err := ConvertMeasure("weight", "talent", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := conversionValue(t, r, "kg"); got != 34 {
		t.Errorf("1 talent = %v kg, want 34", got)
	}
	if got := conversionValue(t, r, "shekel"); got != 3000 {
		t.Errorf("1 talent = %v shekel, want 3000", got)
	}
}

func TestConvertMeasureChineseAndAliasUnits(t *testing.T) {
	r, err := ConvertMeasure("nt-money", "一錢銀子", 200)
	if err != nil {
		t.Fatal(err)
	}
	if r.Unit != "denarius" {
		t.Errorf("unit = %q, want denarius", r.Unit)
	}
	r, err = ConvertMeasure("length", "肘", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := conversionValue(t, r, "meter"); got != 0.4445 {
		t.Errorf("1 cubit = %v m, want 0.4445", got)
	}
	if got := conversionValue(t, r, "fathom"); math.Abs(got-0.24289617486) > 1e-12 {
		t.Errorf("1 cubit = %v fathom, want 0.24289617486", got)
	}
	if _, err := ConvertMeasure("weight", "kilogram", 34); err != nil {
		t.Errorf("alias kilogram: %v", err)
	}
	if _, err := ConvertMeasure("solid", "歌珥", 1); err != nil {
		t.Errorf("alias 歌珥: %v", err)
	}
}

func TestConvertMeasureErrors(t *testing.T) {
	for _, tc := range []struct {
		category, unit string
		value          float64
	}{
		{"bogus", "talent", 1},
		{"weight", "denarius", 1},
		{"weight", "talent", 0},
		{"weight", "talent", -5},
		{"weight", "", 1},
	} {
		if _, err := ConvertMeasure(tc.category, tc.unit, tc.value); err == nil {
			t.Errorf("ConvertMeasure(%q, %q, %v) succeeded, want error", tc.category, tc.unit, tc.value)
		}
	}
}

func TestMeasureCategoriesComplete(t *testing.T) {
	want := map[string]int{
		"weight": 7, "length": 16, "liquid": 7,
		"solid": 8, "ot-money": 8, "nt-money": 8,
	}
	if len(MeasureCategories()) != 6 {
		t.Fatalf("categories = %d, want 6", len(MeasureCategories()))
	}
	for _, c := range MeasureCategories() {
		if len(c.Units) != want[c.Name] {
			t.Errorf("%s units = %d, want %d", c.Name, len(c.Units), want[c.Name])
		}
	}
}
