package fhl

import "testing"

func TestLookupMonth(t *testing.T) {
	for _, q := range []string{"亞筆", "亞筆月", "尼散月", "正月", "1", "Abib", "nisan"} {
		m, err := LookupMonth(q)
		if err != nil || m.Number != 1 {
			t.Errorf("LookupMonth(%q) = %+v, %v; want month 1", q, m, err)
		}
	}
	m, err := LookupMonth("提斯利")
	if err != nil || m.Number != 7 || len(m.Feasts) != 3 {
		t.Errorf("提斯利 = %+v, %v; want month 7 with 3 feasts", m, err)
	}
	if _, err := LookupMonth("13"); err == nil {
		t.Error("LookupMonth(13) should error")
	}
	if _, err := LookupMonth("不存在月"); err == nil {
		t.Error("LookupMonth（不存在月） should error")
	}
}

func TestLookupFeast(t *testing.T) {
	f, err := LookupFeast("住棚節")
	if err != nil || f.Month != 7 || len(f.Refs) == 0 {
		t.Errorf("住棚節 = %+v, %v", f, err)
	}
	f, err = LookupFeast("Passover")
	if err != nil || f.Month != 1 {
		t.Errorf("Passover = %+v, %v", f, err)
	}
	if _, err := LookupFeast("聖誕節"); err == nil {
		t.Error("LookupFeast（聖誕節） should error")
	}
	if len(CalendarMonths) != 12 || len(CalendarFeasts) != 9 {
		t.Errorf("months=%d feasts=%d, want 12/9", len(CalendarMonths), len(CalendarFeasts))
	}
}
