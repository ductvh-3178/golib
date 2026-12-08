package store

import (
	"testing"

	"github.com/ductvh-3178/golib/internal/catalog"
)

var (
	deMen  = catalog.Book{ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Year: 1941, Copies: 2, Available: 2}
	tatDen = catalog.Book{ISBN: "9786041000003", Title: "Tắt đèn", Year: 1937, Copies: 3, Available: 1}
)

func twoBooks() *Repo[string, catalog.Book] {
	r := NewRepo[string, catalog.Book]()
	r.Put(deMen.ISBN, deMen)
	r.Put(tatDen.ISBN, tatDen)
	return r
}

func TestRepoGetExisting(t *testing.T) {
	got, ok := twoBooks().Get(tatDen.ISBN)
	if !ok || got != tatDen {
		t.Errorf("Get(%q) = %+v, %t; want %+v, true", tatDen.ISBN, got, ok, tatDen)
	}
}

func TestRepoGetMissing(t *testing.T) {
	got, ok := twoBooks().Get("000")
	if ok || got != (catalog.Book{}) {
		t.Errorf(`Get("000") = %+v, %t; want zero Book, false`, got, ok)
	}
}

func TestRepoDelete(t *testing.T) {
	r := twoBooks()
	r.Delete(deMen.ISBN)
	if r.Len() != 1 {
		t.Fatalf("Len after Delete = %d, want 1", r.Len())
	}
	if _, ok := r.Get(deMen.ISBN); ok {
		t.Error("deleted book still found")
	}
	r.Delete("000")
	if r.Len() != 1 {
		t.Errorf("Len after deleting missing key = %d, want 1", r.Len())
	}
}

func TestRepoPutOverwrites(t *testing.T) {
	r := twoBooks()
	updated := tatDen
	updated.Available = 0
	r.Put(tatDen.ISBN, updated)
	if got, _ := r.Get(tatDen.ISBN); r.Len() != 2 || got.Available != 0 {
		t.Errorf("after overwrite: Len = %d, Available = %d; want 2, 0", r.Len(), got.Available)
	}
}

func TestRepoMembersIndependentOfBooks(t *testing.T) {
	books := twoBooks()
	members := NewRepo[int, catalog.Member]()
	members.Put(1, catalog.Member{ID: 1, Name: "An"})
	members.Delete(2)
	if books.Len() != 2 || members.Len() != 1 {
		t.Errorf("Len books = %d, members = %d; want 2, 1", books.Len(), members.Len())
	}
	if m, ok := members.Get(1); !ok || m.Name != "An" {
		t.Errorf("members.Get(1) = %+v, %t", m, ok)
	}
}

func TestRepoZeroLenWhenEmpty(t *testing.T) {
	if n := NewRepo[int, catalog.Member]().Len(); n != 0 {
		t.Errorf("empty Len = %d, want 0", n)
	}
}
