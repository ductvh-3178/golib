package catalog

import "iter"

func OnShelfSeq(books []Book) iter.Seq[Book] {
	return func(yield func(Book) bool) {
		for _, b := range books {
			if b.Available <= 0 {
				continue
			}
			if !yield(b) {
				return
			}
		}
	}
}

func Indexed(books []Book) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for i, b := range books {
			if !yield(i+1, b.Title) {
				return
			}
		}
	}
}
