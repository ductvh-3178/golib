package catalog

// TitlesGrow starts from a nil slice, so append reallocates the backing array
// each time it runs out of room (doubling while small, then ~1.25x): about a
// dozen allocations for 1,000 books, and every old array becomes garbage.
func TitlesGrow(books []Book) []string {
	var titles []string
	for _, b := range books {
		titles = append(titles, b.Title)
	}
	return titles
}

// TitlesPrealloc knows the final length up front, so make reserves the whole
// backing array once: exactly one allocation, no copying while appending.
func TitlesPrealloc(books []Book) []string {
	titles := make([]string, 0, len(books))
	for _, b := range books {
		titles = append(titles, b.Title)
	}
	return titles
}

// IndexByISBN sizes the map for len(books) entries so it never has to grow
// and rehash while being filled.
func IndexByISBN(books []Book) map[string]int {
	index := make(map[string]int, len(books))
	for i, b := range books {
		index[b.ISBN] = i
	}
	return index
}
