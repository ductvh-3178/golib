package catalog

import (
	"fmt"
	"strings"
)

func parseLine(line string) Book {
	parts := strings.Split(line, ";")
	return Book{ISBN: parts[0], Title: parts[1]}
}

func safeParse(line string) (b Book, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("dòng %q: %v", line, r)
		}
	}()
	return parseLine(line), nil
}

func ImportLines(lines []string) ([]Book, []error) {
	var books []Book
	var errs []error
	for _, line := range lines {
		b, err := safeParse(line)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		books = append(books, b)
	}
	return books, errs
}
