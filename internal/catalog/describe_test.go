package catalog

import "testing"

func TestDescribe(t *testing.T) {
	eb := EBook{Book: Book{ID: 2, Title: "Học Go", Year: 2024, Genre: Tech, Copies: 3, Available: 3}, FileSizeMB: 12}
	var nilBook *Book
	cases := []struct {
		name string
		in   any
		want string
	}{
		{"int", 42, "int 42"},
		{"string", "Go", `string "Go"`},
		{"genre is Stringer", Tech, "Stringer Tech"},
		{"float falls to default", 3.14, "kiểu khác float64"},
		{"untyped nil", nil, "nil"},
		{"ebook uses its own String", eb, "Stringer #2 Học Go (2024) [Tech] 3/3 [ebook 12MB]"},
		{"book value", Book{ID: 1, Title: "Go", Year: 2023, Genre: Tech}, "Stringer #1 Go (2023) [Tech] 0/0"},
		{"typed nil pointer is not nil case", nilBook, "Stringer <nil>"},
		{"slice falls to default", []int{1}, "kiểu khác []int"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("Describe panicked: %v", r)
				}
			}()
			if got := Describe(tc.in); got != tc.want {
				t.Errorf("Describe(%#v) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestEBookPromotedBorrow(t *testing.T) {
	eb := EBook{Book: Book{Copies: 3, Available: 3}, FileSizeMB: 12}
	if !eb.Borrow() || eb.Available != 2 {
		t.Errorf("eb.Borrow() left Available = %d, want 2", eb.Available)
	}
	if !eb.IsAvailable() {
		t.Error("promoted IsAvailable = false, want true")
	}
}
