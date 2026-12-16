package importer

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func parseLine(line string) (catalog.Book, error) {
	parts := strings.Split(line, ";")
	if len(parts) != 3 {
		return catalog.Book{}, fmt.Errorf("dòng %q: cần 3 trường ISBN;Title;Year, có %d", line, len(parts))
	}
	year, err := strconv.Atoi(strings.TrimSpace(parts[2]))
	if err != nil {
		return catalog.Book{}, fmt.Errorf("dòng %q: năm không hợp lệ: %w", line, err)
	}
	b := catalog.Book{
		ISBN:      strings.TrimSpace(parts[0]),
		Title:     strings.TrimSpace(parts[1]),
		Year:      year,
		Copies:    1,
		Available: 1,
	}
	if err := b.Validate(); err != nil {
		return catalog.Book{}, fmt.Errorf("dòng %q: %w", line, err)
	}
	return b, nil
}
