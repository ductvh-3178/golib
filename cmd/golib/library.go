package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
	"github.com/ductvh-3178/golib/internal/store"
)

type library struct {
	mu      sync.Mutex
	dataDir string
	books   *store.MemoryStore
	loans   *catalog.Library
	members *store.Repo[int, catalog.Member]
	now     func() time.Time
}

func defaultMembers() []catalog.Member {
	return []catalog.Member{
		{ID: 1, Name: "Nguyễn Văn An"},
		{ID: 2, Name: "Trần Thị Bình"},
	}
}

func newLibrary(dataDir string, books []catalog.Book, members []catalog.Member) *library {
	st := store.NewMemoryStore()
	for _, b := range books {
		st.Add(b)
	}
	lib := &library{
		dataDir: dataDir,
		books:   st,
		loans:   catalog.NewLibrary(st),
		members: store.NewRepo[int, catalog.Member](),
		now:     time.Now,
	}
	for _, m := range members {
		lib.members.Put(m.ID, m)
	}
	return lib
}

func openLibrary(dataDir string) (*library, error) {
	books, err := store.LoadFile(filepath.Join(dataDir, "books.csv"))
	if err != nil {
		return nil, err
	}
	return newLibrary(dataDir, books, defaultMembers()), nil
}

func (l *library) save() error {
	if err := os.MkdirAll(l.dataDir, 0o755); err != nil {
		return fmt.Errorf("lưu catalog: %w", err)
	}
	if err := store.SaveFile(filepath.Join(l.dataDir, "books.csv"), l.books.List()); err != nil {
		return fmt.Errorf("lưu catalog: %w", err)
	}
	return nil
}

func (l *library) saveReport() (path string, err error) {
	path = filepath.Join(l.dataDir, "report.txt")
	if err := os.MkdirAll(l.dataDir, 0o755); err != nil {
		return path, fmt.Errorf("ghi báo cáo: %w", err)
	}
	if err := store.SaveReport(path, l.books.List()); err != nil {
		return path, fmt.Errorf("ghi báo cáo: %w", err)
	}
	return path, nil
}

func (l *library) snapshot() []catalog.Book {
	return l.books.List()
}
