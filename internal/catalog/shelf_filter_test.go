package catalog

import (
	"slices"
	"testing"
)

func TestOnShelfKeepsInputIntact(t *testing.T) {
	in := sampleBooks()
	backup := slices.Clone(in)

	got := OnShelf(in)

	if want := []string{"Dế Mèn phiêu lưu ký", "Tắt đèn"}; !slices.Equal(bookTitles(got), want) {
		t.Errorf("OnShelf titles = %v, want %v", bookTitles(got), want)
	}
	if in[1].Title != "Số Đỏ" {
		t.Errorf("input[1] overwritten: got %q, want %q", in[1].Title, "Số Đỏ")
	}
	if !slices.Equal(in, backup) {
		t.Errorf("input changed: %v, want %v", bookTitles(in), bookTitles(backup))
	}
}

func TestOnShelfResultDoesNotShareInputArray(t *testing.T) {
	in := sampleBooks()
	backup := slices.Clone(in)

	got := OnShelf(in)
	got = append(got, Book{ISBN: "x", Title: "sách thêm", Available: 1})
	got[0].Title = "đã sửa"

	if !slices.Equal(in, backup) {
		t.Errorf("writing to the result changed the input: %v", bookTitles(in))
	}
}

func TestOnShelfEdgeCases(t *testing.T) {
	cases := []struct {
		name string
		in   []Book
		want int
	}{
		{"nil input", nil, 0},
		{"nothing available", []Book{{ISBN: "1", Available: 0}, {ISBN: "2", Available: -1}}, 0},
		{"all available", []Book{{ISBN: "1", Available: 1}, {ISBN: "2", Available: 3}}, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := OnShelf(tc.in); len(got) != tc.want {
				t.Errorf("len(OnShelf) = %d, want %d", len(got), tc.want)
			}
		})
	}
}

func TestOnShelfSubsliceAppendWithFullSliceExpression(t *testing.T) {
	books := sampleBooks()
	backup := slices.Clone(books)
	extra := Book{ISBN: "x", Title: "sách thêm", Available: 1}

	shared := books[:2]
	_ = append(shared, extra)
	if books[2] != extra {
		t.Fatalf("books[:2] append should reuse the backing array, books[2] = %q", books[2].Title)
	}

	books = slices.Clone(backup)
	capped := books[:2:2]
	capped = append(capped, extra)

	if !slices.Equal(books, backup) {
		t.Errorf("books[:2:2] append wrote into the original array: %v", bookTitles(books))
	}
	if len(capped) != 3 || capped[2] != extra {
		t.Errorf("capped = %v, want first two books then sách thêm", bookTitles(capped))
	}
}
