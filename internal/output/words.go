package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// RenderWordAnalysis writes a qp.php word analysis response to writer in the
// requested format.
func RenderWordAnalysis(writer io.Writer, format string, response fhl.QPResponse) error {
	switch format {
	case FormatText:
		return renderWordAnalysisText(writer, response)
	case FormatJSON:
		return renderWordAnalysisJSON(writer, response)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func renderWordAnalysisText(w io.Writer, response fhl.QPResponse) error {
	if len(response.Records) == 0 {
		_, err := fmt.Fprintln(w, "（無字彙分析資料）")
		return err
	}

	// The first record (wid=0) is the verse summary.
	summary := response.Records[0]
	header := summary.ChineseF
	if header == "" {
		header = summary.ChineseS
	}
	if header == "" {
		header = summary.English
	}
	if _, err := fmt.Fprintf(w, "%s %d:%d 字彙分析\n", header, summary.Chapter, summary.Verse); err != nil {
		return err
	}

	// Original-language verse text (may contain CRLF; normalize).
	word := strings.ReplaceAll(summary.Word, "\r\n", "\n")
	word = strings.ReplaceAll(word, "\r", "\n")
	if _, err := fmt.Fprintf(w, "原文：%s\n", word); err != nil {
		return err
	}

	// Direct translation.
	exp := strings.ReplaceAll(summary.Explain, "\r\n", "\n")
	exp = strings.ReplaceAll(exp, "\r", "\n")
	if _, err := fmt.Fprintf(w, "直譯：%s\n", exp); err != nil {
		return err
	}

	// Word analysis records (wid >= 1).
	wordRecs := response.Records[1:]
	if len(wordRecs) == 0 {
		return nil
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}

	for _, rec := range wordRecs {
		snTag := ""
		if rec.StrongNum != "" {
			snTag = fmt.Sprintf(" [%s]", rec.StrongNum)
		}
		if _, err := fmt.Fprintf(w, "%3d. %s%s\n", rec.WordIndex, rec.Word, snTag); err != nil {
			return err
		}
		if rec.ProType != "" || rec.WordForm != "" {
			info := rec.ProType
			if rec.WordForm != "" {
				if info != "" {
					info += "，"
				}
				info += rec.WordForm
			}
			if _, err := fmt.Fprintf(w, "     詞性/分析：%s\n", info); err != nil {
				return err
			}
		}
		if rec.Original != "" {
			if _, err := fmt.Fprintf(w, "     原型：%s\n", rec.Original); err != nil {
				return err
			}
		}
		if rec.Explain != "" {
			if _, err := fmt.Fprintf(w, "     意義：%s\n", rec.Explain); err != nil {
				return err
			}
		}
		if rec.Remark != "" {
			if _, err := fmt.Fprintf(w, "     備註：%s\n", rec.Remark); err != nil {
				return err
			}
		}
	}
	return nil
}

func renderWordAnalysisJSON(w io.Writer, response fhl.QPResponse) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(response)
}
