package store

import (
	"fmt"
	"strings"
)

func Report(r BookReader) string {
	var sb strings.Builder
	books := r.List()
	for _, b := range books {
		fmt.Fprintln(&sb, b)
	}
	fmt.Fprintf(&sb, "tổng: %d đầu sách, %d còn trên kệ\n", len(books), CountAvailable(r))
	return sb.String()
}
