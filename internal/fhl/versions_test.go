package fhl

import "testing"

func TestKnownVersions_NotEmpty(t *testing.T) {
	if len(KnownVersions) == 0 {
		t.Error("KnownVersions must not be empty")
	}
}

func TestKnownVersions_NoEmptyFields(t *testing.T) {
	for i, v := range KnownVersions {
		if v.Code == "" {
			t.Errorf("KnownVersions[%d] has empty Code", i)
		}
		if v.Name == "" {
			t.Errorf("KnownVersions[%d] has empty Name", i)
		}
	}
}

func TestKnownVersions_ContainsExpected(t *testing.T) {
	want := map[string]string{
		"unv":     "和合本",
		"kjv":     "欽定本",
		"tcv2019": "現代中文譯本2019版",
		"erv":     "ERV",
	}
	index := make(map[string]string, len(KnownVersions))
	for _, v := range KnownVersions {
		index[v.Code] = v.Name
	}
	for code, name := range want {
		if got, ok := index[code]; !ok {
			t.Errorf("KnownVersions missing code %q", code)
		} else if got != name {
			t.Errorf("KnownVersions[%q].Name = %q, want %q", code, got, name)
		}
	}
}

func TestKnownVersions_CountAndUnique(t *testing.T) {
	if len(KnownVersions) != 95 { // 94 homepage versions + org alias
		t.Errorf("want 95 versions (94+org), got %d", len(KnownVersions))
	}
	seen := map[string]bool{}
	for _, v := range KnownVersions {
		if seen[v.Code] {
			t.Errorf("duplicate code %q", v.Code)
		}
		seen[v.Code] = true
		if v.Category == "" {
			t.Errorf("version %q has empty category", v.Code)
		}
	}
	for _, code := range []string{"niv2011", "org", "tcv95", "bhs", "hakka"} {
		if !seen[code] {
			t.Errorf("missing code %q", code)
		}
	}
}

func TestFilterVersions(t *testing.T) {
	all, ok := FilterVersions("")
	if !ok || len(all) != len(KnownVersions) {
		t.Errorf("empty category: ok=%v len=%d", ok, len(all))
	}
	en, ok := FilterVersions("英文")
	if !ok || len(en) != 8 {
		t.Errorf("英文: ok=%v len=%d, want 8", ok, len(en))
	}
	if _, ok := FilterVersions("不存在"); ok {
		t.Error("unknown category should report not ok")
	}
	if len(VersionCategories()) != 8 {
		t.Errorf("want 8 categories, got %v", VersionCategories())
	}
}
