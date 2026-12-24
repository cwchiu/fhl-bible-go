package fhl

import (
	"fmt"
	"math"
	"strings"
)

// MeasureUnit is one unit in a biblical weights-and-measures category.
// Ratio is how many of this unit equal one of the category's base unit
// (the first unit listed), matching the FHL measurement page:
// https://bible.fhl.net/new/measurement.html
type MeasureUnit struct {
	Slug    string   `json:"unit"`
	NameZH  string   `json:"name_zh"`
	Ratio   float64  `json:"-"`
	Aliases []string `json:"-"`
}

// MeasureCategory is one conversion table from the FHL measurement page.
type MeasureCategory struct {
	Name       string        `json:"category"`
	NameZH     string        `json:"name_zh"`
	Units      []MeasureUnit `json:"units"`
	SourceRefs []string      `json:"source_refs"`
}

// MeasureConversion is one converted value.
type MeasureConversion struct {
	Unit   string  `json:"unit"`
	NameZH string  `json:"name_zh"`
	Value  float64 `json:"value"`
}

// MeasureResult is the outcome of one conversion: the input plus its value
// expressed in every unit of the category.
type MeasureResult struct {
	Category    string              `json:"category"`
	CategoryZH  string              `json:"category_zh"`
	Unit        string              `json:"unit"`
	NameZH      string              `json:"name_zh"`
	Value       float64             `json:"value"`
	Conversions []MeasureConversion `json:"conversions"`
	SourceRefs  []string            `json:"source_refs"`
	Source      string              `json:"source"`
}

const measureSourceURL = "https://bible.fhl.net/new/measurement.html"

// measureCategories transcribes the six ratio tables on the FHL measurement
// page. Unit order follows the page's input fields; note the length table
// places 噚 (fathom, input L16) before 一日路程 in the visual layout.
var measureCategories = []MeasureCategory{
	{
		Name: "weight", NameZH: "重量",
		SourceRefs: []string{"出 38:25-27", "結 45:12", "出 30:13"},
		Units: []MeasureUnit{
			{Slug: "talent", NameZH: "他連得", Ratio: 1},
			{Slug: "mina", NameZH: "彌拿", Ratio: 60},
			{Slug: "shekel", NameZH: "舍客勒", Ratio: 3000},
			{Slug: "beka", NameZH: "比加", Ratio: 6000},
			{Slug: "gerah", NameZH: "季拉", Ratio: 60000},
			{Slug: "kg", NameZH: "公斤", Ratio: 34, Aliases: []string{"kilogram", "kilograms"}},
			{Slug: "lb", NameZH: "磅", Ratio: 74.9571691, Aliases: []string{"pound", "pounds"}},
		},
	},
	{
		Name: "length", NameZH: "長度",
		SourceRefs: []string{},
		Units: []MeasureUnit{
			{Slug: "cubit", NameZH: "肘", Ratio: 1},
			{Slug: "palm", NameZH: "掌", Ratio: 6, Aliases: []string{"handbreadth"}},
			{Slug: "finger", NameZH: "指", Ratio: 84, Aliases: []string{"fingerbreadth"}},
			{Slug: "span", NameZH: "虎口", Ratio: 2},
			{Slug: "pace", NameZH: "步", Ratio: 0.5},
			{Slug: "zhang", NameZH: "丈", Ratio: 0.14573770491},
			{Slug: "reed", NameZH: "竿", Ratio: 0.166666667},
			{Slug: "sabbath-day-journey", NameZH: "安息日路程", Ratio: 0.0005, Aliases: []string{"sabbath_journey"}},
			{Slug: "fathom", NameZH: "噚", Ratio: 0.24289617486},
			{Slug: "day-journey", NameZH: "一日路程", Ratio: 0.000120135135, Aliases: []string{"days_journey"}},
			{Slug: "li", NameZH: "里", Ratio: 0.000300337838},
			{Slug: "meter", NameZH: "公尺", Ratio: 0.4445, Aliases: []string{"metre", "meters", "m"}},
			{Slug: "foot", NameZH: "英呎", Ratio: 1.45833333, Aliases: []string{"feet", "ft"}},
			{Slug: "km", NameZH: "公里", Ratio: 0.0004445, Aliases: []string{"kilometer", "kilometre"}},
			{Slug: "mile", NameZH: "英里", Ratio: 0.000276199495, Aliases: []string{"miles"}},
			{Slug: "inch", NameZH: "英吋", Ratio: 17.49999996, Aliases: []string{"inches", "in"}},
		},
	},
	{
		Name: "liquid", NameZH: "液體容量",
		SourceRefs: []string{"結 45:14"},
		Units: []MeasureUnit{
			{Slug: "homer", NameZH: "賀梅珥", Ratio: 1},
			{Slug: "barrel", NameZH: "桶", Ratio: 5.69844847},
			{Slug: "bath", NameZH: "罷特", Ratio: 10},
			{Slug: "hin", NameZH: "欣", Ratio: 62.8571429},
			{Slug: "sheng", NameZH: "升", Ratio: 200},
			{Slug: "log", NameZH: "羅革", Ratio: 800},
			{Slug: "liter", NameZH: "公升", Ratio: 220, Aliases: []string{"litre", "liters", "l"}},
		},
	},
	{
		Name: "solid", NameZH: "固體容量",
		SourceRefs: []string{"出 16:36", "王下 6:25"},
		Units: []MeasureUnit{
			{Slug: "homer", NameZH: "賀梅珥", Ratio: 1, Aliases: []string{"歌珥", "柯珥", "cor", "kor"}},
			{Slug: "ephah", NameZH: "伊法", Ratio: 10},
			{Slug: "seah", NameZH: "細亞", Ratio: 30.1369863},
			{Slug: "omer", NameZH: "俄梅珥", Ratio: 95.6937799},
			{Slug: "dou", NameZH: "斗", Ratio: 24.9716232},
			{Slug: "jar", NameZH: "罐", Ratio: 536.585366},
			{Slug: "liter", NameZH: "公升", Ratio: 220, Aliases: []string{"litre", "liters", "l"}},
			{Slug: "kab", NameZH: "卡布", Ratio: 180},
		},
	},
	{
		Name: "ot-money", NameZH: "舊約錢幣",
		SourceRefs: []string{"出 38:26", "代上 21:25", "撒下 24:24", "代上 29:4", "出 38:27", "出 30:13", "代上 29:7", "拉 2:69"},
		Units: []MeasureUnit{
			{Slug: "talent-gold", NameZH: "他連得（金）", Ratio: 1, Aliases: []string{"他連得金", "gold-talent"}},
			{Slug: "talent-silver", NameZH: "他連得（銀）", Ratio: 15, Aliases: []string{"他連得銀", "silver-talent"}},
			{Slug: "shekel-gold", NameZH: "舍客勒（金）", Ratio: 3000, Aliases: []string{"舍客勒金", "gold-shekel"}},
			{Slug: "shekel-silver", NameZH: "舍客勒（銀）", Ratio: 45000, Aliases: []string{"舍客勒銀", "silver-shekel"}},
			{Slug: "daric-gold", NameZH: "達利克（金）", Ratio: 4500, Aliases: []string{"達利克金", "gold-daric"}},
			{Slug: "daric-silver", NameZH: "達利克（銀）", Ratio: 90000, Aliases: []string{"達利克銀", "silver-daric"}},
			{Slug: "beka", NameZH: "比加", Ratio: 90000},
			{Slug: "gerah", NameZH: "季拉", Ratio: 900000},
		},
	},
	{
		Name: "nt-money", NameZH: "新約錢幣",
		SourceRefs: []string{"可 12:42"},
		Units: []MeasureUnit{
			{Slug: "lepton", NameZH: "小錢", Ratio: 1},
			{Slug: "kodrantes", NameZH: "一文錢", Ratio: 0.5, Aliases: []string{"大錢", "quadrans"}},
			{Slug: "assarius", NameZH: "一分銀子", Ratio: 0.125},
			{Slug: "denarius", NameZH: "一錢銀子", Ratio: 0.0078125, Aliases: []string{"得拿利", "denarii"}},
			{Slug: "shekel", NameZH: "舍客勒", Ratio: 0.001953125},
			{Slug: "mina", NameZH: "一錠銀子", Ratio: 0.000078125, Aliases: []string{"彌拿", "minas"}},
			{Slug: "talent", NameZH: "一千銀子", Ratio: 0.0000013020833333333333, Aliases: []string{"talents"}},
			{Slug: "argurion", NameZH: "塊錢", Ratio: 0.001953125},
		},
	},
}

// MeasureCategories returns all six conversion tables.
func MeasureCategories() []MeasureCategory {
	return measureCategories
}

// MeasureCategoryNames returns the valid category names, for enums and errors.
func MeasureCategoryNames() []string {
	names := make([]string, len(measureCategories))
	for i, c := range measureCategories {
		names[i] = c.Name
	}
	return names
}

func findMeasureCategory(name string) (MeasureCategory, bool) {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, c := range measureCategories {
		if c.Name == name || c.NameZH == name {
			return c, true
		}
	}
	return MeasureCategory{}, false
}

func (c MeasureCategory) findUnit(unit string) (MeasureUnit, bool) {
	unit = strings.TrimSpace(unit)
	lower := strings.ToLower(unit)
	for _, u := range c.Units {
		if u.Slug == lower || u.NameZH == unit {
			return u, true
		}
		for _, a := range u.Aliases {
			if a == lower || a == unit {
				return u, true
			}
		}
	}
	return MeasureUnit{}, false
}

// ConvertMeasure converts value in unit of category into every unit of the
// category. Unit accepts the English slug, the Chinese name, or an alias.
// Value must be positive and finite.
func ConvertMeasure(category, unit string, value float64) (MeasureResult, error) {
	cat, ok := findMeasureCategory(category)
	if !ok {
		return MeasureResult{}, fmt.Errorf("unknown category %q (valid: %s; run measure --list)", category, strings.Join(MeasureCategoryNames(), ", "))
	}
	if value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return MeasureResult{}, fmt.Errorf("value must be a positive number, got %v", value)
	}
	from, ok := cat.findUnit(unit)
	if !ok {
		slugs := make([]string, len(cat.Units))
		for i, u := range cat.Units {
			slugs[i] = u.Slug + "（" + u.NameZH + "）"
		}
		return MeasureResult{}, fmt.Errorf("unknown unit %q in category %s (valid: %s; run measure --list)", unit, cat.Name, strings.Join(slugs, ", "))
	}
	base := value / from.Ratio
	conversions := make([]MeasureConversion, len(cat.Units))
	for i, u := range cat.Units {
		conversions[i] = MeasureConversion{Unit: u.Slug, NameZH: u.NameZH, Value: base * u.Ratio}
	}
	return MeasureResult{
		Category:    cat.Name,
		CategoryZH:  cat.NameZH,
		Unit:        from.Slug,
		NameZH:      from.NameZH,
		Value:       value,
		Conversions: conversions,
		SourceRefs:  cat.SourceRefs,
		Source:      measureSourceURL,
	}, nil
}
