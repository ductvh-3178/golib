package catalog

func OnShelf(books []Book) []Book {
	out := make([]Book, 0, len(books))
	for _, b := range books {
		if b.Available > 0 {
			out = append(out, b)
		}
	}
	return out
}
