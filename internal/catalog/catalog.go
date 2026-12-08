package catalog

import (
	"fmt"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var titles []string

func init() {
	fmt.Println("catalog: init")
}

func Add(title string) {
	titles = append(titles, normalize(title))
}

func normalize(title string) string {
	return strings.TrimSpace(title)
}

func Count() int {
	return len(titles)
}

func NormalizeAuthor(name string) string {
	return cases.Title(language.Vietnamese).String(name)
}
