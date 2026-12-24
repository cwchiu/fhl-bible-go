package output

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// RenderPlaces writes a validated sobj.php response to writer in the
// requested format. With sitesOnly, objects (is_site=0) are filtered
// out and record_count is adjusted. JSON output preserves every record
// field verbatim, including the full objpath polyline.
func RenderPlaces(writer io.Writer, format string, response fhl.SObjResponse, sitesOnly bool) error {
	if sitesOnly {
		response = filterSites(response)
	}
	for i := range response.Records {
		if response.Records[i].DetailURL == "" {
			response.Records[i].DetailURL = fhl.PlaceDetailURL(int(response.Records[i].ID))
		}
	}
	switch format {
	case FormatText:
		return renderPlacesText(writer, response)
	case FormatJSON:
		if response.Records == nil {
			response.Records = []fhl.PlaceRec{}
		}
		return encodeJSON(writer, response)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func filterSites(response fhl.SObjResponse) fhl.SObjResponse {
	records := make([]fhl.PlaceRec, 0, len(response.Records))
	for _, rec := range response.Records {
		if rec.IsSite != 0 {
			records = append(records, rec)
		}
	}
	response.Records = records
	response.RecordCount = fhl.FlexibleInt(len(records))
	return response
}

func renderPlacesText(w io.Writer, response fhl.SObjResponse) error {
	if len(response.Records) == 0 {
		_, err := fmt.Fprintln(w, "查無地點或物件資料。")
		return err
	}
	if _, err := fmt.Fprintf(w, "共 %d 筆\n", len(response.Records)); err != nil {
		return err
	}
	for _, rec := range response.Records {
		if _, err := fmt.Fprintln(w, placeLine(rec)); err != nil {
			return err
		}
		if exp := strings.TrimSpace(rec.Exp5); exp != "" {
			if _, err := fmt.Fprintf(w, "  %s\n", exp); err != nil {
				return err
			}
		}
	}
	return nil
}

// placeLine renders one record as:
// 伯利恆 (Bethlehem) 現代名：Beit Lahm [地點] 31.705,35.202 [有照片/影音]
func placeLine(rec fhl.PlaceRec) string {
	var b strings.Builder
	name := firstNonEmpty(rec.CName, rec.C1Name, rec.C2Name, rec.EName, rec.MName, rec.Other)
	if name == "" {
		name = fmt.Sprintf("#%d", rec.ID)
	}
	b.WriteString(name)
	if rec.EName != "" && rec.EName != name {
		fmt.Fprintf(&b, " (%s)", rec.EName)
	}
	if rec.MName != "" && rec.MName != name && rec.MName != rec.EName {
		fmt.Fprintf(&b, " 現代名：%s", rec.MName)
	}
	if rec.IsSite != 0 {
		b.WriteString(" [地點]")
	} else {
		b.WriteString(" [物件]")
	}
	if points := objPathPoints(rec.ObjPath); len(points) > 0 {
		fmt.Fprintf(&b, " %s", points[0])
		if len(points) > 1 {
			kind := "路線"
			if rec.OType == 2 {
				kind = "範圍"
			}
			fmt.Fprintf(&b, "（%s，共 %d 點）", kind, len(points))
		}
	}
	if rec.HasCollect != 0 {
		b.WriteString(" [有照片/影音]")
	}
	if url := fhl.PlaceDetailURL(int(rec.ID)); url != "" {
		fmt.Fprintf(&b, " 詳情：%s", url)
	}
	return b.String()
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// objPathPoints splits an objpath coordinate string into its "lat,lon"
// points. Upstream stores coordinates as a flat comma-separated list
// ("lat,lon" for one point, "lat,lon,lat,lon,..." for a polyline or
// polygon, sometimes with a space after the comma), so numbers are
// extracted and paired up.
func objPathPoints(objPath string) []string {
	fields := strings.FieldsFunc(objPath, func(r rune) bool {
		return r == ',' || r == ';' || r == '|' || r == ' ' || r == '\t' || r == '\r' || r == '\n'
	})
	numbers := make([]string, 0, len(fields))
	for _, field := range fields {
		if _, err := strconv.ParseFloat(field, 64); err == nil {
			numbers = append(numbers, field)
		}
	}
	points := make([]string, 0, len(numbers)/2)
	for i := 0; i+1 < len(numbers); i += 2 {
		points = append(points, numbers[i]+","+numbers[i+1])
	}
	return points
}

// RenderPlaceDetail writes a detail page markdown result.
func RenderPlaceDetail(writer io.Writer, format string, detail fhl.PlaceDetail) error {
	switch format {
	case FormatText:
		_, err := fmt.Fprintf(writer, "來源：%s\n\n%s\n", detail.Source, detail.Markdown)
		if err == nil && detail.Truncated {
			_, err = fmt.Fprintln(writer, "\n（內容已截斷，完整內容見來源連結）")
		}
		return err
	case FormatJSON:
		return encodeJSON(writer, detail)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}
