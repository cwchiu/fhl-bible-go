package output

import (
	"fmt"
	"io"

	"github.com/cwchiu/fhl-bible-go/internal/fhl"
)

// renderAggregateText writes an aggregate ranking table: the exact total
// followed by one line per book or chapter, most matches first.
func renderAggregateText(w io.Writer, total int, aggregate *fhl.SearchAggregate) error {
	if _, err := fmt.Fprintf(w, "共 %d 筆\n", total); err != nil {
		return err
	}
	for i, count := range aggregate.Counts {
		label := fmt.Sprintf("%s (%s)", count.Name, count.Engs)
		if count.Chapter != nil {
			if *count.Chapter == 0 {
				label += "（整卷導論）"
			} else {
				label += fmt.Sprintf(" 第 %d 章", *count.Chapter)
			}
		}
		if _, err := fmt.Fprintf(w, "%d. %s %d\n", i+1, label, count.Count); err != nil {
			return err
		}
	}
	return nil
}
