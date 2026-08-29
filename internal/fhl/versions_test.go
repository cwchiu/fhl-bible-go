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
		"kjv":     "KJV",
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
