package store

import (
	"slices"
	"testing"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func seededStore(t *testing.T) *MemoryStore {
	t.Helper()
	s := NewMemoryStore()
	for _, b := range []catalog.Book{
		{Title: "Dế Mèn phiêu lưu ký", Copies: 2, Available: 2},
		{Title: "Vũ trụ", Copies: 1, Available: 0},
		{Title: "Số Đỏ", Copies: 3, Available: 1},
	} {
		s.Add(b)
	}
	return s
}

func TestMemoryStore(t *testing.T) {
	cases := []struct {
		name  string
		check func(t *testing.T, s *MemoryStore)
	}{
		{"Add assigns IDs 1, 2, 3", func(t *testing.T, s *MemoryStore) {
			fresh := NewMemoryStore()
			var ids []int
			for _, title := range []string{"A", "B", "C"} {
				ids = append(ids, fresh.Add(catalog.Book{ID: 99, Title: title}))
			}
			if !slices.Equal(ids, []int{1, 2, 3}) {
				t.Errorf("IDs = %v, want [1 2 3]", ids)
			}
			if b, _ := fresh.Get(2); b.ID != 2 || b.Title != "B" {
				t.Errorf("Get(2) = %+v, want ID 2 title B", b)
			}
		}},
		{"Get existing ID", func(t *testing.T, s *MemoryStore) {
			b, ok := s.Get(3)
			if !ok || b.Title != "Số Đỏ" {
				t.Errorf("Get(3) = %v, %v; want Số Đỏ, true", b, ok)
			}
		}},
		{"Get unknown ID returns ok false", func(t *testing.T, s *MemoryStore) {
			if b, ok := s.Get(42); ok || b != (catalog.Book{}) {
				t.Errorf("Get(42) = %v, %v; want zero, false", b, ok)
			}
		}},
		{"Update unknown ID returns false", func(t *testing.T, s *MemoryStore) {
			if s.Update(catalog.Book{ID: 42, Title: "lạ"}) {
				t.Error("Update(ID 42) = true, want false")
			}
			if _, ok := s.Get(42); ok {
				t.Error("Update of unknown ID inserted a book")
			}
		}},
		{"Update existing ID", func(t *testing.T, s *MemoryStore) {
			b, _ := s.Get(2)
			b.Available = 1
			if !s.Update(b) {
				t.Fatal("Update(ID 2) = false, want true")
			}
			if got, _ := s.Get(2); got.Available != 1 {
				t.Errorf("after Update Available = %d, want 1", got.Available)
			}
		}},
		{"List sorted by ID", func(t *testing.T, s *MemoryStore) {
			var ids []int
			for _, b := range s.List() {
				ids = append(ids, b.ID)
			}
			if !slices.Equal(ids, []int{1, 2, 3}) {
				t.Errorf("List IDs = %v, want [1 2 3]", ids)
			}
		}},
		{"List on empty store", func(t *testing.T, s *MemoryStore) {
			if n := len(NewMemoryStore().List()); n != 0 {
				t.Errorf("len(List) = %d, want 0", n)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.check(t, seededStore(t))
		})
	}
}

func TestCountAvailable(t *testing.T) {
	cases := []struct {
		name  string
		store Store
		want  int
	}{
		{"empty store", NewMemoryStore(), 0},
		{"seeded store skips Vũ trụ", seededStore(t), 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CountAvailable(tc.store); got != tc.want {
				t.Errorf("CountAvailable = %d, want %d", got, tc.want)
			}
		})
	}
}
