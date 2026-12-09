package main

import (
	"github.com/ductvh-3178/golib/internal/catalog"
	"github.com/ductvh-3178/golib/internal/store"
)

type library struct {
	order   []string
	books   *store.Repo[string, catalog.Book]
	members *store.Repo[int, catalog.Member]
}

func defaultBooks() []catalog.Book {
	return []catalog.Book{
		{ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Year: 1941, Genre: catalog.Fiction, Copies: 2, Available: 2},
		{ISBN: "9786041000002", Title: "Vũ trụ", Author: "Carl Sagan", Year: 2020, Genre: catalog.Science, Copies: 1, Available: 0},
		{ISBN: "9786041000003", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: catalog.Fiction, Copies: 3, Available: 1},
		{ISBN: "9786041000004", Title: "Đại Việt sử ký", Author: "Ngô Sĩ Liên", Year: 1479, Genre: catalog.History, Copies: 1, Available: 1},
		{ISBN: "9786041000005", Title: "Go", Author: "Alan Donovan", Year: 2023, Genre: catalog.Tech, Copies: 2, Available: 2},
	}
}

func defaultMembers() []catalog.Member {
	return []catalog.Member{
		{ID: 1, Name: "Nguyễn Văn An"},
		{ID: 2, Name: "Trần Thị Bình"},
	}
}

func newLibrary(books []catalog.Book, members []catalog.Member) *library {
	lib := &library{
		books:   store.NewRepo[string, catalog.Book](),
		members: store.NewRepo[int, catalog.Member](),
	}
	for _, b := range books {
		if _, exists := lib.books.Get(b.ISBN); !exists {
			lib.order = append(lib.order, b.ISBN)
		}
		lib.books.Put(b.ISBN, b)
	}
	for _, m := range members {
		lib.members.Put(m.ID, m)
	}
	return lib
}

func (l *library) snapshot() []catalog.Book {
	out := make([]catalog.Book, 0, len(l.order))
	for _, isbn := range l.order {
		if b, ok := l.books.Get(isbn); ok {
			out = append(out, b)
		}
	}
	return out
}
