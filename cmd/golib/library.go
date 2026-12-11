package main

import (
	"github.com/ductvh-3178/golib/internal/catalog"
	"github.com/ductvh-3178/golib/internal/store"
)

type library struct {
	books   *catalog.Library
	members *store.Repo[int, catalog.Member]
}

func defaultBooks() []catalog.Book {
	return []catalog.Book{
		{ID: 1, ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Year: 1941, Genre: catalog.Fiction, Copies: 2, Available: 2},
		{ID: 2, ISBN: "9786041000002", Title: "Vũ trụ", Author: "Carl Sagan", Year: 2020, Genre: catalog.Science, Copies: 1, Available: 0},
		{ID: 3, ISBN: "9786041000003", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: catalog.Fiction, Copies: 3, Available: 1},
		{ID: 4, ISBN: "9786041000004", Title: "Đại Việt sử ký", Author: "Ngô Sĩ Liên", Year: 1479, Genre: catalog.History, Copies: 1, Available: 1},
		{ID: 5, ISBN: "9786041000005", Title: "Go", Author: "Alan Donovan", Year: 2023, Genre: catalog.Tech, Copies: 2, Available: 2},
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
		books:   catalog.NewLibrary(books),
		members: store.NewRepo[int, catalog.Member](),
	}
	for _, m := range members {
		lib.members.Put(m.ID, m)
	}
	return lib
}

func (l *library) snapshot() []catalog.Book {
	return l.books.Books()
}
