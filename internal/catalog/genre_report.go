package catalog

import "fmt"

func (c *Catalog) CountByGenre() map[Genre]int {
	counts := make(map[Genre]int)
	for _, b := range c.books {
		counts[b.Genre]++
	}
	return counts
}

func (c *Catalog) GroupByGenre() map[Genre][]Book {
	groups := make(map[Genre][]Book)
	for _, b := range c.books {
		groups[b.Genre] = append(groups[b.Genre], b)
	}
	return groups
}

var _ fmt.Stringer = Genre(0)

func (g Genre) String() string { return genreName(g) }

func genreName(g Genre) string {
	switch g {
	case Fiction:
		return "Fiction"
	case Science:
		return "Science"
	case History:
		return "History"
	case Tech:
		return "Tech"
	default:
		return fmt.Sprintf("Genre(%d)", int(g))
	}
}
