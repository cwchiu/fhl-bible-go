package fhl

import "testing"

func TestAllBooks_Count(t *testing.T) {
	if got := len(AllBooks); got != 66 {
		t.Errorf("want 66 books, got %d", got)
	}
}

func TestAllBooks_IDs(t *testing.T) {
	for i, b := range AllBooks {
		if want := i + 1; b.ID != want {
			t.Errorf("AllBooks[%d].ID = %d, want %d", i, b.ID, want)
		}
	}
}

func TestAllBooks_NoEmptyFields(t *testing.T) {
	for _, b := range AllBooks {
		if b.English == "" {
			t.Errorf("book %d has empty English name", b.ID)
		}
		if b.Engs == "" {
			t.Errorf("book %d has empty Engs abbreviation", b.ID)
		}
		if b.Chinese == "" {
			t.Errorf("book %d has empty Chinese name", b.ID)
		}
	}
}

func TestAllBooks_KeyAbbreviations(t *testing.T) {
	cases := []struct {
		id   int
		engs string
	}{
		{2, "Ex"},
		{5, "Deut"},
		{9, "1 Sam"},
		{40, "Matt"},
		{43, "John"},
		{46, "1 Cor"},
		{52, "1 Thess"},
		{62, "1 John"},
		{65, "Jude"},
	}
	for _, c := range cases {
		b := AllBooks[c.id-1]
		if b.Engs != c.engs {
			t.Errorf("book %d: Engs = %q, want %q", c.id, b.Engs, c.engs)
		}
	}
}

func TestAllBooks_FirstAndLast(t *testing.T) {
	first := AllBooks[0]
	if first.ID != 1 || first.Engs != "Gen" {
		t.Errorf("first book: want ID=1 Engs=Gen, got ID=%d Engs=%q", first.ID, first.Engs)
	}
	last := AllBooks[65]
	if last.ID != 66 || last.Engs != "Rev" {
		t.Errorf("last book: want ID=66 Engs=Rev, got ID=%d Engs=%q", last.ID, last.Engs)
	}
}
