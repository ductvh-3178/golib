package catalog

import "testing"

func TestNormalizeAuthor(t *testing.T) {
	got := NormalizeAuthor("nguyễn nhật ánh")
	want := "Nguyễn Nhật Ánh"
	if got != want {
		t.Errorf("NormalizeAuthor(%q) = %q, want %q", "nguyễn nhật ánh", got, want)
	}
}
