package fhl

import (
	"fmt"
	"strconv"
	"strings"
)

// CalendarSource is the FHL topical entry this static table is curated from.
const CalendarSource = "FHL MONTH 主題 T0003429 (https://bible.fhl.net/new/t.php?N=3&k=3429)"

// CalendarNote warns that Gregorian equivalents are approximate only.
const CalendarNote = "約略公曆月僅供參考：希伯來曆為陰曆，每年與公曆漂移約 11 天並以閏月校正，不做精確日期換算。"

// CalendarMonth is one month of the Hebrew religious year (Nisan = 1).
type CalendarMonth struct {
	Number          int      `json:"number"`
	NameZh          string   `json:"name_zh"`
	AliasesZh       []string `json:"aliases_zh,omitempty"`
	NameEn          string   `json:"name_en"`
	ApproxGregorian string   `json:"approx_gregorian"`
	Feasts          []string `json:"feasts,omitempty"`
	Refs            []string `json:"refs"`
}

// CalendarFeast is one biblical feast with its date and scripture references.
type CalendarFeast struct {
	NameZh string   `json:"name_zh"`
	NameEn string   `json:"name_en"`
	Month  int      `json:"month"`
	DateZh string   `json:"date_zh"`
	Refs   []string `json:"refs"`
}

// CalendarMonths lists the twelve months in religious-year order.
var CalendarMonths = []CalendarMonth{
	{1, "亞筆月", []string{"尼散月", "正月"}, "Abib / Nisan", "四月", []string{"逾越節", "除酵節", "初熟節"}, []string{"出 12:2", "出 13:4", "申 16:1", "尼 2:1", "斯 3:7"}},
	{2, "西弗月", []string{"以珥月"}, "Ziv / Iyar", "五月", nil, []string{"王上 6:1,37", "民 1:1,18", "民 9:10-11"}},
	{3, "西彎月", nil, "Sivan", "六月", []string{"七七節"}, []string{"斯 8:9", "代下 15:10"}},
	{4, "搭模斯月", nil, "Tammuz", "七月", nil, []string{"耶 39:2", "耶 52:6-7"}},
	{5, "五月", []string{"阿布月"}, "Av", "八月", nil, []string{"民 33:38", "王下 25:8-10"}},
	{6, "以祿月", nil, "Elul", "九月", nil, []string{"尼 6:15", "該 1:14-15"}},
	{7, "以他念月", []string{"提斯利月"}, "Ethanim / Tishri", "十月", []string{"吹角節", "贖罪日", "住棚節"}, []string{"王上 8:2", "利 23:24,27", "尼 8:13-15"}},
	{8, "布勒月", []string{"瑪西班月"}, "Bul / Marcheshvan", "十一月", nil, []string{"王上 6:38"}},
	{9, "基斯流月", nil, "Kislev", "十二月", []string{"修殿節"}, []string{"拉 10:9", "耶 36:9,22", "亞 7:1"}},
	{10, "提別月", nil, "Tebeth", "一月", nil, []string{"斯 2:16", "王下 25:1"}},
	{11, "細罷特月", nil, "Shebat", "二月", nil, []string{"亞 1:7"}},
	{12, "亞達月", nil, "Adar", "三月", []string{"普珥節"}, []string{"斯 3:7", "斯 9:1-26", "拉 6:15"}},
}

// CalendarFeasts lists the major feasts with dates and references.
var CalendarFeasts = []CalendarFeast{
	{"逾越節", "Passover", 1, "正月十四日黃昏", []string{"出 12:1-28", "利 23:5", "申 16:1-2"}},
	{"除酵節", "Feast of Unleavened Bread", 1, "正月十五日起七日", []string{"出 12:15-20", "利 23:6-8"}},
	{"初熟節", "Feast of Firstfruits", 1, "除酵節期間安息日的次日", []string{"利 23:9-14"}},
	{"七七節", "Feast of Weeks / Pentecost", 3, "初熟節後第七個安息日的次日（共五十日）", []string{"利 23:15-22", "申 16:9-10", "徒 2:1"}},
	{"吹角節", "Feast of Trumpets", 7, "七月初一", []string{"利 23:23-25", "民 29:1-6"}},
	{"贖罪日", "Day of Atonement", 7, "七月初十", []string{"利 16", "利 23:26-32"}},
	{"住棚節", "Feast of Tabernacles / Booths", 7, "七月十五日起七日（第八日嚴肅會）", []string{"利 23:33-36", "申 16:13-15", "尼 8:13-15"}},
	{"普珥節", "Purim", 12, "亞達月十四日（書珊城十五日）", []string{"斯 9:20-32"}},
	{"修殿節", "Feast of Dedication / Hanukkah", 9, "基斯流月二十五日起八日", []string{"約 10:22"}},
}

// LookupMonth finds a month by number (1-12), Chinese name/alias (with or
// without 月）, or English name.
func LookupMonth(query string) (CalendarMonth, error) {
	q := strings.TrimSpace(query)
	if n, err := strconv.Atoi(q); err == nil {
		if n >= 1 && n <= 12 {
			return CalendarMonths[n-1], nil
		}
		return CalendarMonth{}, fmt.Errorf("month number must be 1-12, got %d", n)
	}
	for _, m := range CalendarMonths {
		names := append([]string{m.NameZh, strings.TrimSuffix(m.NameZh, "月")}, m.AliasesZh...)
		for _, a := range m.AliasesZh {
			names = append(names, strings.TrimSuffix(a, "月"))
		}
		for _, name := range names {
			if q == name {
				return m, nil
			}
		}
		for _, en := range strings.Split(m.NameEn, " / ") {
			if strings.EqualFold(q, en) {
				return m, nil
			}
		}
	}
	return CalendarMonth{}, fmt.Errorf("unknown month %q (valid: 1-12 or %s)", query, strings.Join(monthNames(), ", "))
}

// LookupFeast finds a feast by Chinese or English name.
func LookupFeast(query string) (CalendarFeast, error) {
	q := strings.TrimSpace(query)
	for _, f := range CalendarFeasts {
		if q == f.NameZh || strings.EqualFold(q, f.NameEn) {
			return f, nil
		}
		for _, en := range strings.Split(f.NameEn, " / ") {
			if strings.EqualFold(q, en) {
				return f, nil
			}
		}
	}
	return CalendarFeast{}, fmt.Errorf("unknown feast %q (valid: %s)", query, strings.Join(feastNames(), ", "))
}

func monthNames() []string {
	names := make([]string, len(CalendarMonths))
	for i, m := range CalendarMonths {
		names[i] = m.NameZh
	}
	return names
}

func feastNames() []string {
	names := make([]string, len(CalendarFeasts))
	for i, f := range CalendarFeasts {
		names[i] = f.NameZh
	}
	return names
}
