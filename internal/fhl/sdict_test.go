package fhl

import (
	"errors"
	"strings"
	"testing"
)

const sdictFixture = `<!doctype html>
<html lang="zh_tw"><head><meta charset="utf-8"><title>keyword:愛 </title></head><body>查詢關鍵字：愛<br/><center>信望愛中文新約字典 2 筆<br/><table border=1>
<tr><td align=center><a href="s.php?N=0&k=00025">00025</a></td><td>25 agapao {ag-ap-ah'-o}
 珍愛,喜歡,愛上</td></tr>
<tr><td align=center><a href="s.php?N=0&k=00026">00026</a></td><td>26 agape {ag-ah'-pay}  重視,喜歡,愛上</td></tr>
</table>
<center>浸宣中文新約字典 1 筆<br/><table border=1>
<tr><td align=center><a href="s.php?N=0&k=00026">00026</a></td><td>浸宣授權內容不得輸出</td></tr>
</table>
<center>英文新約字典 1 筆<br/><table border=1>
<tr><td align=center><a href="s.php?N=0&k=00026">00026</a></td><td>26 agape {ag-ah'-pay}</td></tr>
</table>
</body></html>`

func TestParseDictKeywordHTML_SectionsAndLicensedDiscarded(t *testing.T) {
	resp, err := ParseDictKeywordHTML([]byte(sdictFixture), DictKeywordQuery{Testament: DictNT, Keyword: "愛"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Sections) != 2 {
		t.Fatalf("sections = %d, want 2 (fhl-zh + en)", len(resp.Sections))
	}
	if resp.Sections[0].Source != "fhl-zh" || resp.Sections[0].Total != 2 || len(resp.Sections[0].Entries) != 2 {
		t.Fatalf("zh section = %+v", resp.Sections[0])
	}
	if resp.Sections[0].Entries[1].SN != "00026" || !strings.Contains(resp.Sections[0].Entries[1].Summary, "agape") {
		t.Fatalf("entry = %+v", resp.Sections[0].Entries[1])
	}
	if resp.Sections[1].Source != "en" || resp.Sections[1].Total != 1 {
		t.Fatalf("en section = %+v", resp.Sections[1])
	}
	for _, s := range resp.Sections {
		for _, e := range s.Entries {
			if strings.Contains(e.Summary, "浸宣") {
				t.Fatalf("licensed 浸宣 content leaked: %+v", e)
			}
		}
	}
}

func TestParseDictKeywordHTML_NotFound(t *testing.T) {
	body := `<center>信望愛中文新約字典 0 筆<br/><table border=1>
</table>
<center>浸宣中文新約字典 0 筆<br/><table border=1>
</table>
<center>英文新約字典 0 筆<br/><table border=1>
</table>`
	resp, err := ParseDictKeywordHTML([]byte(body), DictKeywordQuery{Testament: DictNT, Keyword: "zzz"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Sections) != 2 || resp.Sections[0].Total != 0 {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestParseDictKeywordHTML_BadFormat(t *testing.T) {
	_, err := ParseDictKeywordHTML([]byte("<html>unexpected</html>"), DictKeywordQuery{Testament: DictNT, Keyword: "愛"})
	if !errors.Is(err, ErrInvalidSDictResponse) {
		t.Fatalf("err = %v, want ErrInvalidSDictResponse", err)
	}
	// Count mismatch is a format error, not silent truncation.
	bad := strings.Replace(sdictFixture, "信望愛中文新約字典 2 筆", "信望愛中文新約字典 5 筆", 1)
	if _, err := ParseDictKeywordHTML([]byte(bad), DictKeywordQuery{Testament: DictNT, Keyword: "愛"}); !errors.Is(err, ErrInvalidSDictResponse) {
		t.Fatalf("count mismatch err = %v", err)
	}
}

func TestDictKeywordQuery_Validate(t *testing.T) {
	if err := (DictKeywordQuery{Testament: 2, Keyword: "愛"}).Validate(); err == nil {
		t.Fatal("testament 2 should fail")
	}
	if err := (DictKeywordQuery{Testament: DictNT, Keyword: " "}).Validate(); err == nil {
		t.Fatal("blank keyword should fail")
	}
	form, err := DictKeywordQuery{Testament: DictOT, Keyword: "愛"}.Form()
	if err != nil || form.Get("N") != "1" || form.Get("keyword") != "愛" {
		t.Fatalf("form = %v err = %v", form, err)
	}
}
