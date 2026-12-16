package importer

import (
	"fmt"
	"testing"
)

func catalogLines(total, distinct int) []string {
	lines := make([]string, 0, total)
	for i := range total {
		n := i % distinct
		lines = append(lines, fmt.Sprintf("978%010d;Sách %d;2024", n, n))
	}
	return lines
}

func TestImportAll(t *testing.T) {
	lines := append(catalogLines(1000, 900), "bad-line", "123;Go;2015")
	for _, workers := range []int{0, 1, 8, 2000} {
		t.Run(fmt.Sprintf("workers=%d", workers), func(t *testing.T) {
			st := NewSafeStore()
			added, bad := ImportAll(lines, workers, st)
			t.Logf("added=%d bad=%d", added, bad)
			if added != 900 || bad != 2 || st.Len() != 900 {
				t.Errorf("added=%d bad=%d len=%d, want 900, 2, 900", added, bad, st.Len())
			}
			if b, ok := st.Get("9780000000899"); !ok || b.Title != "Sách 899" {
				t.Errorf("Get(9780000000899) = %+v, %v", b, ok)
			}
		})
	}
}

func TestImportAllSkipsISBNsAlreadyStored(t *testing.T) {
	st := NewSafeStore()
	lines := catalogLines(50, 50)
	ImportAll(lines, 4, st)
	if added, bad := ImportAll(lines, 4, st); added != 0 || bad != 0 || st.Len() != 50 {
		t.Errorf("second import: added=%d bad=%d len=%d, want 0, 0, 50", added, bad, st.Len())
	}
	if added, bad := ImportAll(nil, 4, st); added != 0 || bad != 0 {
		t.Errorf("empty import: added=%d bad=%d, want 0, 0", added, bad)
	}
}
