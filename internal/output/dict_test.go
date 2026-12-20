package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

func dictResponse() fhl.SDResponse {
	return fhl.SDResponse{
		Status:      "success",
		RecordCount: 1,
		Records: []fhl.DictRec{{
			SN:       "00026",
			DicText:  "26 agape\r\n\r\n源自 SNG00025\r\n",
			EDicText: "26 agape\n\nfrom 25",
			DicType:  fhl.DictNT,
			Original: "ἀγάπη",
			SameWords: []fhl.SameWord{
				{Word: "ἀγαπάω", CSN: "00025", CCount: "143", Explain: "愛"},
			},
		}},
	}
}

func TestRenderDict_Text(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderDict(&buf, FormatText, dictResponse()); err != nil {
		t.Fatalf("RenderDict: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"ἀγάπη（SNG00026，新約希臘文）", "源自 SNG00025", "from 25",
		"同源字", "ἀγαπάω", "SNG00025", "143"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\r") {
		t.Errorf("output contains CR:\n%q", out)
	}
}

func TestRenderDict_TextNotFound(t *testing.T) {
	var buf bytes.Buffer
	resp := fhl.SDResponse{Status: "success", RecordCount: 0}
	if err := RenderDict(&buf, FormatText, resp); err != nil {
		t.Fatalf("RenderDict: %v", err)
	}
	if !strings.Contains(buf.String(), "查無") {
		t.Errorf("want not-found message, got %q", buf.String())
	}
}

func TestRenderDict_JSON(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderDict(&buf, FormatJSON, dictResponse()); err != nil {
		t.Fatalf("RenderDict: %v", err)
	}
	if !strings.Contains(buf.String(), `"sn": "00026"`) {
		t.Errorf("want JSON sn field, got %q", buf.String())
	}
}

func TestRenderDict_BadFormat(t *testing.T) {
	if err := RenderDict(&bytes.Buffer{}, "yaml", dictResponse()); err == nil {
		t.Error("want error for unsupported format")
	}
}

func TestRenderDict_TextOT(t *testing.T) {
	resp := fhl.SDResponse{
		Status:      "success",
		RecordCount: 1,
		Records: []fhl.DictRec{{
			SN:       "00026",
			DicText:  "26 Abiygayil\r\n源自 SNH00001\r\n",
			DicType:  fhl.DictOT,
			Original: "אֲבִיגַיִל",
			SameWords: []fhl.SameWord{
				{Word: "אָב", CSN: "00001", CCount: "1211", Explain: "父親"},
			},
		}},
	}
	var buf bytes.Buffer
	if err := RenderDict(&buf, FormatText, resp); err != nil {
		t.Fatalf("RenderDict: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"אֲבִיגַיִל（SNH00026，舊約希伯來文）", "（SNH00001）"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "SNG00026") || strings.Contains(out, "新約") {
		t.Errorf("OT output must not use SNG/NT label:\n%s", out)
	}
}
