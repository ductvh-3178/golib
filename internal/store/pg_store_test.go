package store

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func TestOpenDBErrors(t *testing.T) {
	if _, err := OpenDB(t.Context(), ""); err == nil {
		t.Error("OpenDB accepted an empty DSN")
	}
	_, err := OpenDB(t.Context(), "postgres://golib:s3cret@127.0.0.1:1/golib")
	if err == nil || !strings.HasPrefix(err.Error(), "ping db:") || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("err = %v, want it to start with ping db: and hide the password", err)
	}
}

func TestPGStoreBooks(t *testing.T) {
	s, ctx := NewPGStore(testDB(t)), t.Context()
	if books, err := s.ListBooks(ctx); err != nil || len(books) != 0 {
		t.Fatalf("ListBooks on an empty table = %v, %v", books, err)
	}
	full, err := s.CreateBook(ctx, catalog.Book{ID: 99, ISBN: "9780000000001", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: catalog.Tech, Copies: 3, Available: 2})
	if err != nil || full.ID != 1 {
		t.Fatalf("CreateBook = %+v, %v; want ID 1 whatever ID was given", full, err)
	}
	if got, err := s.GetBook(ctx, 1); err != nil || got != full {
		t.Errorf("GetBook = %+v, %v; want %+v", got, err, full)
	}
	if _, err := s.CreateBook(ctx, catalog.Book{ISBN: full.ISBN, Title: "khác"}); !errors.Is(err, catalog.ErrDuplicateISBN) {
		t.Errorf("CreateBook with a taken ISBN err = %v, want ErrDuplicateISBN", err)
	}
	if _, err := s.CreateBook(ctx, catalog.Book{ISBN: "9780000000002", Copies: 1, Available: 2}); err == nil || errors.Is(err, catalog.ErrDuplicateISBN) {
		t.Errorf("more available than copies err = %v, want a check violation", err)
	}
	if _, err := s.GetBook(ctx, 99); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("GetBook(99) err = %v, want ErrNotFound", err)
	}
	bare, err := s.CreateBook(ctx, catalog.Book{ISBN: "9780000000003", Title: "B"})
	if err != nil {
		t.Fatal(err)
	}
	if books, err := s.ListBooks(ctx); err != nil || !slices.Equal(books, []catalog.Book{full, bare}) {
		t.Errorf("ListBooks = %+v, %v", books, err)
	}
}

func TestPGStoreDeleteBook(t *testing.T) {
	s, ctx := NewPGStore(testDB(t)), t.Context()
	for _, isbn := range []string{"9780000000001", "9780000000002"} {
		if _, err := s.CreateBook(ctx, catalog.Book{ISBN: isbn, Copies: 1, Available: 1}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Borrow(ctx, 2, 1, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteBook(ctx, 1); err != nil {
		t.Errorf("DeleteBook(1) = %v", err)
	}
	if err := s.DeleteBook(ctx, 1); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("second delete err = %v, want ErrNotFound", err)
	}
	if err := s.DeleteBook(ctx, 2); !errors.Is(err, catalog.ErrBookOnLoan) {
		t.Errorf("delete of a book on loan err = %v, want ErrBookOnLoan", err)
	}
	mustExec(t, s.db, `UPDATE loans SET returned_at = now()`)
	mustExec(t, s.db, `UPDATE books SET available = copies`)
	if err := s.DeleteBook(ctx, 2); !errors.Is(err, catalog.ErrBookHasHistory) {
		t.Errorf("delete of a returned book err = %v, want ErrBookHasHistory", err)
	}
	if n := countLoans(t, s); n != 1 {
		t.Errorf("%d loans left, want the history kept", n)
	}
}

func TestPGStoreImportBooks(t *testing.T) {
	s, ctx := NewPGStore(testDB(t)), t.Context()
	if _, err := s.CreateBook(ctx, catalog.Book{ISBN: "9780000000001"}); err != nil {
		t.Fatal(err)
	}
	batch := []catalog.Book{
		{ISBN: "9780000000003", Title: "C", Author: "X", Year: 2000, Genre: catalog.History, Copies: 2, Available: 2},
		{ISBN: "9780000000002", Title: `B, "{}"`, Copies: 1, Available: 1},
	}
	var idx *catalog.IndexError
	for name, extra := range map[string]string{"taken": "9780000000001", "repeated": "9780000000003"} {
		_, err := s.ImportBooks(ctx, append(slices.Clone(batch), catalog.Book{ISBN: extra}))
		if !errors.As(err, &idx) || idx.Index != 2 || !errors.Is(err, catalog.ErrDuplicateISBN) || !strings.Contains(err.Error(), "SQLSTATE 23505") {
			t.Errorf("%s ISBN err = %v, want IndexError{2, ErrDuplicateISBN} with SQLSTATE 23505", name, err)
		}
	}
	if _, err := s.ImportBooks(ctx, append(slices.Clone(batch), catalog.Book{ISBN: "9780000000009", Available: 5})); err == nil {
		t.Error("import accepted a book the table refuses")
	}
	if books, _ := s.ListBooks(ctx); len(books) != 1 {
		t.Fatalf("refused imports left %d books, want 1", len(books))
	}
	if n, err := s.ImportBooks(ctx, batch); n != 2 || err != nil {
		t.Fatalf("ImportBooks = %d, %v", n, err)
	}
	books, err := s.ListBooks(ctx)
	if err != nil || len(books) != 3 {
		t.Fatalf("ListBooks = %+v, %v", books, err)
	}
	for i, got := range books[1:] {
		got.ID = 0
		if got != batch[i] {
			t.Errorf("imported book %d = %+v, want %+v", i, got, batch[i])
		}
	}
	if n, err := s.ImportBooks(ctx, nil); n != 0 || err != nil {
		t.Errorf("empty import = %d, %v", n, err)
	}
}

func TestPGStoreUnknownYearIsNull(t *testing.T) {
	s, ctx := NewPGStore(testDB(t)), t.Context()
	if _, err := s.CreateBook(ctx, catalog.Book{ISBN: "9780000000001"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ImportBooks(ctx, []catalog.Book{{ISBN: "9780000000002"}, {ISBN: "9780000000003", Year: 1941}}); err != nil {
		t.Fatal(err)
	}
	var nulls int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM books WHERE year IS NULL`).Scan(&nulls); err != nil || nulls != 2 {
		t.Errorf("%d books with a NULL year, %v; want 2", nulls, err)
	}
	for id, want := range map[int]bool{1: false, 2: false, 3: true} {
		b, err := s.GetBook(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if out, err := json.Marshal(b); err != nil || strings.Contains(string(out), `"year"`) != want {
			t.Errorf("book %d = %s, %v; want a year key: %v", id, out, err, want)
		}
	}
}
