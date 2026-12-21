package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

func placesResponse() fhl.SObjResponse {
	return fhl.SObjResponse{
		RecordCount: 3,
		Records: []fhl.PlaceRec{
			{ID: 101, EName: "Bethlehem", MName: "Beit Lahm", CName: "伯利恆",
				HSNum: json.RawMessage("1035"), OType: 0, ObjPath: "31.705,35.202",
				Exp5: "大衛的故鄉", IsSite: 1, HasCollect: 1, Related: json.RawMessage(`"x"`)},
			{ID: 102, EName: "Jordan", CName: "約旦河", OType: 1,
				ObjPath: "33.2,35.6,32.5,35.5,31.8,35.5", IsSite: 1},
			{ID: 103, EName: "bread", CName: "餅", OType: 0, ObjPath: "", IsSite: 0},
		},
	}
}

func TestRenderPlaces_Text(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderPlaces(&buf, FormatText, placesResponse(), false); err != nil {
		t.Fatalf("RenderPlaces error: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"共 3 筆",
		"伯利恆 (Bethlehem) 現代名：Beit Lahm [地點] 31.705,35.202 [有照片/影音]",
		"  大衛的故鄉",
		"約旦河 (Jordan) [地點] 33.2,35.6（路線，共 3 點）",
		"餅 (bread) [物件]",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("text output missing %q:\n%s", want, out)
		}
	}
	// Text shows only the first polyline point.
	if strings.Contains(out, "32.5,35.5") {
		t.Errorf("text output must not dump the full polyline:\n%s", out)
	}
}

func TestRenderPlaces_SitesOnly(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderPlaces(&buf, FormatText, placesResponse(), true); err != nil {
		t.Fatalf("RenderPlaces error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "共 2 筆") || strings.Contains(out, "餅") {
		t.Errorf("sites-only must hide objects:\n%s", out)
	}

	buf.Reset()
	if err := RenderPlaces(&buf, FormatJSON, placesResponse(), true); err != nil {
		t.Fatalf("RenderPlaces error: %v", err)
	}
	var decoded fhl.SObjResponse
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("decode JSON: %v", err)
	}
	if decoded.RecordCount != 2 || len(decoded.Records) != 2 {
		t.Errorf("sites-only JSON count must be adjusted: %+v", decoded)
	}
}

func TestRenderPlaces_JSONPreservesFields(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderPlaces(&buf, FormatJSON, placesResponse(), false); err != nil {
		t.Fatalf("RenderPlaces error: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		`"objpath": "33.2,35.6,32.5,35.5,31.8,35.5"`, // full polyline
		`"hsnum": 1035`,
		`"related": "x"`,
		`"is_site": 1`,
		`"has_collect": 1`,
		`"exp5": "大衛的故鄉"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("JSON output missing %q:\n%s", want, out)
		}
	}
}

func TestRenderPlaces_Empty(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderPlaces(&buf, FormatText, fhl.SObjResponse{RecordCount: 0}, false); err != nil {
		t.Fatalf("RenderPlaces error: %v", err)
	}
	if !strings.Contains(buf.String(), "查無地點或物件資料") {
		t.Errorf("empty result must print a friendly message, got %q", buf.String())
	}

	// Sites-only filtering everything out is also a friendly empty.
	objectsOnly := fhl.SObjResponse{RecordCount: 1,
		Records: []fhl.PlaceRec{{ID: 103, CName: "餅", IsSite: 0}}}
	buf.Reset()
	if err := RenderPlaces(&buf, FormatText, objectsOnly, true); err != nil {
		t.Fatalf("RenderPlaces error: %v", err)
	}
	if !strings.Contains(buf.String(), "查無地點或物件資料") {
		t.Errorf("filtered-empty must print a friendly message, got %q", buf.String())
	}
}

func TestRenderPlaces_PolygonAndSpacedPoint(t *testing.T) {
	// Real upstream shapes: a polygon is a flat comma-separated
	// coordinate list (otype 2), and a single point may contain a
	// space after the comma.
	resp := fhl.SObjResponse{RecordCount: 2, Records: []fhl.PlaceRec{
		{ID: 604, EName: "Judah", CName: "猶大", OType: 2,
			ObjPath: "32.14,34.77,31.90,34.70,31.60,34.48", IsSite: 1, HasCollect: 1},
		{ID: 56, EName: "Moab", MName: "Wadi I Mujib Canyon", CName: "摩押", OType: 0,
			ObjPath: "31.496845, 35.782841", IsSite: 1},
	}}
	var buf bytes.Buffer
	if err := RenderPlaces(&buf, FormatText, resp, false); err != nil {
		t.Fatalf("RenderPlaces error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "猶大 (Judah) [地點] 32.14,34.77（範圍，共 3 點） [有照片/影音]") {
		t.Errorf("polygon line wrong:\n%s", out)
	}
	if !strings.Contains(out, "摩押 (Moab) 現代名：Wadi I Mujib Canyon [地點] 31.496845,35.782841") {
		t.Errorf("spaced point line wrong:\n%s", out)
	}
}
