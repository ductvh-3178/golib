package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func TestSharedStoreReplace(t *testing.T) {
	s := NewSharedStore([]catalog.Book{{Title: "A"}, {Title: "B"}})
	if id := s.Add(catalog.Book{Title: "C"}); id != 3 {
		t.Errorf("Add id = %d, want 3", id)
	}
	s.Replace([]catalog.Book{{ID: 9, Title: "X"}})
	got := s.List()
	if len(got) != 1 || got[0].ID != 1 || got[0].Title != "X" {
		t.Errorf("after Replace List = %+v, want only X as #1", got)
	}
	if !s.Update(catalog.Book{ID: 1, Title: "Y"}) || s.Update(catalog.Book{ID: 2}) {
		t.Error("Update should accept #1 and reject #2")
	}
	if b, ok := s.Get(1); !ok || b.Title != "Y" {
		t.Errorf("Get(1) = %+v, %v", b, ok)
	}
}

func TestSharedStoreConcurrentReplaceAndRead(t *testing.T) {
	s := NewSharedStore(nil)
	small := []catalog.Book{{Title: "A"}}
	large := []catalog.Book{{Title: "A"}, {Title: "B"}, {Title: "C"}}
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Go(func() {
			for range 200 {
				if i%2 == 0 {
					s.Replace(small)
					s.Replace(large)
					continue
				}
				if n := len(s.List()); n != 0 && n != 1 && n != 3 {
					t.Errorf("List saw %d books: a half-swapped catalog", n)
				}
				s.Get(1)
			}
		})
	}
	wg.Wait()
}

func TestSharedStoreReloadFrom(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	header := "id,isbn,title,author,year,genre,copies,available\n"
	good := write("good.csv", header+"1,9786041000001,Dế Mèn phiêu lưu ký,Tô Hoài,1941,Fiction,2,2\n2,9786041000003,Số Đỏ,Vũ Trọng Phụng,1936,Fiction,3,3\n")
	cases := []struct {
		name      string
		path      string
		wantN     int
		wantErr   error
		wantBooks int
	}{
		{"file mới hợp lệ", good, 2, nil, 2},
		{"chỉ có dòng tiêu đề là catalog rỗng hợp lệ", write("empty.csv", header), 0, nil, 0},
		{"file mất thì giữ catalog cũ", filepath.Join(dir, "missing.csv"), 0, fs.ErrNotExist, 1},
		{"file hỏng thì giữ catalog cũ", write("bad.csv", header+"1,x,thiếu cột\n"), 0, errors.New("any"), 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSharedStore([]catalog.Book{{Title: "cũ"}})
			n, err := s.ReloadFrom(tc.path)
			if (err != nil) != (tc.wantErr != nil) || tc.wantErr == fs.ErrNotExist && !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("ReloadFrom = %d, %v; want error %v", n, err, tc.wantErr)
			}
			if n != tc.wantN || len(s.List()) != tc.wantBooks {
				t.Errorf("n = %d, catalog has %d books; want %d and %d", n, len(s.List()), tc.wantN, tc.wantBooks)
			}
		})
	}
}
