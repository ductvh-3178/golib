package store

import (
	"bytes"
	"encoding/csv"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ductvh-3178/golib/internal/catalog"
)

const header = "id,isbn,title,author,year,genre,copies,available\n"

func TestCSV(t *testing.T) {
	goBook := catalog.Book{ID: 1, ISBN: "9786041000001", Title: "Go", Author: "Alan Donovan", Year: 2015, Genre: catalog.Tech, Copies: 2, Available: 1}
	comma := catalog.Book{ID: 2, ISBN: "9786041000002", Title: "Tội ác, và hình phạt", Author: "Dostoevsky", Year: 1866, Genre: catalog.Fiction, Copies: 1, Available: 0}
	quoted := catalog.Book{ID: 3, ISBN: "9786041000003", Title: `Sách "lạ"`, Year: 2000, Genre: catalog.History, Copies: 1, Available: 1}
	cases := []struct {
		name string
		in   string
		want []catalog.Book
	}{
		{"chỉ có tiêu đề", header, nil},
		{"một sách", header + "1,9786041000001,Go,Alan Donovan,2015,Tech,2,1\n", []catalog.Book{goBook}},
		{
			"tên có dấu phẩy và dấu nháy",
			header + "2,9786041000002,\"Tội ác, và hình phạt\",Dostoevsky,1866,Fiction,1,0\n" +
				"3,9786041000003,\"Sách \"\"lạ\"\"\",,2000,History,1,1\n",
			[]catalog.Book{comma, quoted},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ReadBooks(strings.NewReader(tc.in))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("ReadBooks = %+v, want %+v", got, tc.want)
			}
			var out bytes.Buffer
			if err := WriteBooks(&out, got); err != nil {
				t.Fatal(err)
			}
			if out.String() != tc.in {
				t.Errorf("round-trip:\n%q\nwant:\n%q", out.String(), tc.in)
			}
		})
	}
}

func TestCSVErrors(t *testing.T) {
	ok := "1,9786041000001,Go,A,2015,Tech,2,1\n"
	cases := []struct {
		name, in, wantText string
		wantErr            error
	}{
		{"thiếu cột", header + ok + "2,9786041000002,C,B,1978,Tech,1\n", "wrong number of fields", csv.ErrFieldCount},
		{"năm không phải số ở dòng 4", header + ok + ok + "3,9786041000003,C,B,abc,Tech,1,1\n", "dòng 4: cột year", strconv.ErrSyntax},
		{"thể loại lạ", header + "1,9786041000001,Go,A,2015,Cooking,2,1\n", "dòng 2: cột genre", catalog.ErrUnknownGenre},
		{"số dòng tính cả tên xuống dòng", header + "1,9786041000001,\"Go\nhai\",A,2015,Tech,2,1\n2,9786041000002,C,B,x,Tech,1,1\n", "dòng 4", strconv.ErrSyntax},
		{"còn nhiều hơn tổng số bản", header + "1,9786041000001,Go,A,2015,Tech,2,3\n", "dòng 2: Available", nil},
		{"isbn sai", header + "1,123,Go,A,2015,Tech,2,1\n", "dòng 2: ISBN", nil},
		{"thiếu tiêu đề", ok, "", ErrBadHeader},
		{"file rỗng", "", "", ErrBadHeader},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			books, err := ReadBooks(strings.NewReader(tc.in))
			if err == nil || books != nil {
				t.Fatalf("ReadBooks = %v, %v; want nil books and an error", books, err)
			}
			t.Log(err)
			if !strings.Contains(err.Error(), tc.wantText) {
				t.Errorf("error %q does not contain %q", err, tc.wantText)
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Errorf("error %v is not %v", err, tc.wantErr)
			}
		})
	}
}

type failWriter struct{ err error }

func (w failWriter) Write([]byte) (int, error) { return 0, w.err }

func TestCSVReportsIOErrors(t *testing.T) {
	ioErr := errors.New("disk gone")
	if _, err := ReadBooks(iotest.ErrReader(ioErr)); !errors.Is(err, ioErr) {
		t.Errorf("ReadBooks = %v, want %v", err, ioErr)
	}
	if err := WriteBooks(failWriter{ioErr}, nil); !errors.Is(err, ioErr) {
		t.Errorf("WriteBooks = %v, want %v", err, ioErr)
	}
}
