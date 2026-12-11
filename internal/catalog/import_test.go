package catalog

import (
	"strings"
	"testing"
)

func TestParseLinePanicsOnMissingSeparator(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("parseLine(bad-line) did not panic")
		}
	}()
	parseLine("bad-line")
}

func TestSafeParse(t *testing.T) {
	cases := []struct {
		line      string
		want      Book
		wantErrIn string
	}{
		{"9786041234567;Go", Book{ISBN: "9786041234567", Title: "Go"}, ""},
		{"9786049876543;Rust;extra", Book{ISBN: "9786049876543", Title: "Rust"}, ""},
		{"bad-line", Book{}, "index out of range [1] with length 1"},
		{"", Book{}, "index out of range [1] with length 1"},
	}
	for _, tc := range cases {
		t.Run(tc.line, func(t *testing.T) {
			got, err := safeParse(tc.line)
			if tc.wantErrIn == "" {
				if err != nil || got != tc.want {
					t.Errorf("safeParse = %+v, %v; want %+v, nil", got, err, tc.want)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErrIn) {
				t.Errorf("safeParse error = %v, want it to contain %q", err, tc.wantErrIn)
			}
			if got != (Book{}) {
				t.Errorf("safeParse book = %+v, want zero on error", got)
			}
		})
	}
}

func TestImportLinesKeepsGoingAfterBadLine(t *testing.T) {
	books, errs := ImportLines([]string{"9786041234567;Go", "bad-line", "9786049876543;Rust"})
	if len(books) != 2 || books[0].Title != "Go" || books[1].Title != "Rust" {
		t.Errorf("books = %v, want Go and Rust", bookTitles(books))
	}
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), `"bad-line"`) {
		t.Errorf("errs = %v, want one error naming bad-line", errs)
	}
}
