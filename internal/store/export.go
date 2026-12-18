package store

import (
	"encoding/csv"
	"io"
	"strconv"
	"strings"
	"time"
)

// ExportCSV writes every bookmark as CSV: id, url, title, tags, visibility, created.
//
// Not wired to an endpoint yet (planned: GET /bookmarks.csv), and not tested,
// so the coverage report flags it as "not called".
func (s *Store) ExportCSV(w io.Writer) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"id", "url", "title", "tags", "visibility", "created"}); err != nil {
		return err
	}
	for _, b := range s.List("") {
		row := []string{
			strconv.FormatInt(b.ID, 10),
			b.URL,
			b.Title,
			strings.Join(b.Tags, " "),
			b.Visibility.String(),
			b.Created.Format(time.RFC3339),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
