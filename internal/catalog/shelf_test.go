package catalog

import (
	"slices"
	"testing"
)

func sampleBooks() []Book {
	return []Book{
		{ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Copies: 2, Available: 2},
		{ISBN: "9786041000002", Title: "Số Đỏ", Copies: 1, Available: 0},
		{ISBN: "9786041000003", Title: "Tắt đèn", Copies: 3, Available: 1},
	}
}

func bookTitles(books []Book) []string {
	var out []string
	for _, b := range books {
		out = append(out, b.Title)
	}
	return out
}

func TestOnShelfSeqCollect(t *testing.T) {
	got := bookTitles(slices.Collect(OnShelfSeq(sampleBooks())))
	want := []string{"Dế Mèn phiêu lưu ký", "Tắt đèn"}
	if !slices.Equal(got, want) {
		t.Errorf("OnShelfSeq titles = %v, want %v", got, want)
	}
}

func TestOnShelfSeqStopsOnBreak(t *testing.T) {
	runs := 0
	for range OnShelfSeq(sampleBooks()) {
		runs++
		break
	}
	if runs != 1 {
		t.Errorf("loop body ran %d times, want 1", runs)
	}
}

func TestOnShelfSeqEmpty(t *testing.T) {
	if got := slices.Collect(OnShelfSeq(nil)); len(got) != 0 {
		t.Errorf("OnShelfSeq(nil) = %v, want empty", got)
	}
}

func TestIndexed(t *testing.T) {
	var nums []int
	var names []string
	for i, title := range Indexed(sampleBooks()) {
		nums = append(nums, i)
		names = append(names, title)
	}
	if !slices.Equal(nums, []int{1, 2, 3}) || !slices.Equal(names, bookTitles(sampleBooks())) {
		t.Errorf("Indexed = %v %v, want [1 2 3] %v", nums, names, bookTitles(sampleBooks()))
	}
}

func TestIndexedStopsOnBreak(t *testing.T) {
	runs := 0
	for range Indexed(sampleBooks()) {
		runs++
		break
	}
	if runs != 1 {
		t.Errorf("loop body ran %d times, want 1", runs)
	}
}
