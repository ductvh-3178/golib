package main

import (
	"errors"
	"strings"
	"testing"
	"testing/iotest"
)

func runScript(t *testing.T, script string) string {
	t.Helper()
	var out strings.Builder
	if err := run(strings.NewReader(script), &out, newLibrary(defaultBooks(), defaultMembers())); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	return out.String()
}

func TestRunCommands(t *testing.T) {
	cases := []struct {
		name, script, want string
	}{
		{
			"list",
			"list\nquit\n",
			"1. Dế Mèn phiêu lưu ký [9786041000001] còn 2/2\n" +
				"2. Vũ trụ [9786041000002] còn 0/1\n" +
				"3. Số Đỏ [9786041000003] còn 1/3\n" +
				"4. Đại Việt sử ký [9786041000004] còn 1/1\n" +
				"5. Go [9786041000005] còn 2/2\n" +
				"tạm biệt\n",
		},
		{
			"borrow until out of stock",
			"borrow 9786041000003\nborrow 9786041000003\nquit\n",
			"đã mượn: Số Đỏ, còn 0/3\nhết sách: Số Đỏ\ntạm biệt\n",
		},
		{
			"return never exceeds copies",
			"return 9786041000002\nreturn 9786041000002\nquit\n",
			"đã trả: Vũ trụ, còn 1/1\nkhông có bản nào đang mượn: Vũ trụ\ntạm biệt\n",
		},
		{
			"unknown isbn",
			"borrow 123\nreturn 123\nquit\n",
			"không tìm thấy: 123\nkhông tìm thấy: 123\ntạm biệt\n",
		},
		{
			"missing or extra isbn",
			"borrow\nreturn 1 2\nquit\n",
			"cách dùng: borrow <isbn>\ncách dùng: return <isbn>\ntạm biệt\n",
		},
		{
			"shelf skips books with nothing available",
			"borrow 9786041000003\nshelf\nquit\n",
			"đã mượn: Số Đỏ, còn 0/3\n" +
				"Dế Mèn phiêu lưu ký [9786041000001] còn 2/2\n" +
				"Đại Việt sử ký [9786041000004] còn 1/1\n" +
				"Go [9786041000005] còn 2/2\n" +
				"tạm biệt\n",
		},
		{
			"borrow persists across commands",
			"borrow 9786041000001\nborrow 9786041000001\nborrow 9786041000001\nlist\nquit\n",
			"đã mượn: Dế Mèn phiêu lưu ký, còn 1/2\n" +
				"đã mượn: Dế Mèn phiêu lưu ký, còn 0/2\n" +
				"hết sách: Dế Mèn phiêu lưu ký\n" +
				"1. Dế Mèn phiêu lưu ký [9786041000001] còn 0/2\n" +
				"2. Vũ trụ [9786041000002] còn 0/1\n" +
				"3. Số Đỏ [9786041000003] còn 1/3\n" +
				"4. Đại Việt sử ký [9786041000004] còn 1/1\n" +
				"5. Go [9786041000005] còn 2/2\n" +
				"tạm biệt\n",
		},
		{
			"titles lists books on shelf",
			"titles\nborrow 9786041000003\ntitles\nquit\n",
			"Dế Mèn phiêu lưu ký\nSố Đỏ\nĐại Việt sử ký\nGo\n" +
				"đã mượn: Số Đỏ, còn 0/3\n" +
				"Dế Mèn phiêu lưu ký\nĐại Việt sử ký\nGo\ntạm biệt\n",
		},
		{
			"newest year",
			"newest\nquit\n",
			"năm xuất bản mới nhất: 2023\ntạm biệt\n",
		},
		{
			"member lookup",
			"member 2\nmember 9\nmember abc\nmember\nquit\n",
			"2. Trần Thị Bình\nkhông tìm thấy bạn đọc: 9\n" +
				"mã bạn đọc không hợp lệ: \"abc\"\ncách dùng: member <id>\ntạm biệt\n",
		},
		{
			"report counts books per genre in genre order",
			"report\nquit\n",
			"Fiction: 2\nScience: 1\nHistory: 1\nTech: 1\ntạm biệt\n",
		},
		{
			"report is stable across runs",
			"report\nreport\nquit\n",
			"Fiction: 2\nScience: 1\nHistory: 1\nTech: 1\n" +
				"Fiction: 2\nScience: 1\nHistory: 1\nTech: 1\ntạm biệt\n",
		},
		{
			"fee table",
			"fees\nquit\n",
			"0 ngày: 0 đ\n5 ngày: 25000 đ\n10 ngày: 50000 đ\n" +
				"15 ngày: 75000 đ\n20 ngày: 100000 đ\n25 ngày: 100000 đ\n" +
				"tạm biệt\n",
		},
		{
			"invalid command",
			"delete 9786041000001\nquit\n",
			"lệnh không hợp lệ: \"delete\"\ntạm biệt\n",
		},
		{
			"blank lines and extra spaces are skipped",
			"\n   \n\t\n  borrow   9786041000001  \nquit\n",
			"đã mượn: Dế Mèn phiêu lưu ký, còn 1/2\ntạm biệt\n",
		},
		{
			"lines after quit are ignored",
			"quit\nlist\n",
			"tạm biệt\n",
		},
		{
			"end of input without quit",
			"borrow 9786041000001",
			"đã mượn: Dế Mèn phiêu lưu ký, còn 1/2\ntạm biệt\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := runScript(t, tc.script); got != tc.want {
				t.Errorf("output mismatch\ngot:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

func TestRunNewestOnEmptyLibrary(t *testing.T) {
	var out strings.Builder
	if err := run(strings.NewReader("newest\ntitles\nlist\nreport\n"), &out, newLibrary(nil, nil)); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "kho chưa có sách\nkho chưa có sách\ntạm biệt\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestNewLibraryKeepsOrderAndDedupes(t *testing.T) {
	books := append(defaultBooks(), defaultBooks()[0])
	lib := newLibrary(books, nil)
	if lib.books.Len() != 5 || len(lib.snapshot()) != 5 {
		t.Errorf("Len = %d, snapshot = %d; want 5, 5", lib.books.Len(), len(lib.snapshot()))
	}
}

func TestRunReportsReadError(t *testing.T) {
	readErr := errors.New("disk gone")
	var out strings.Builder
	err := run(iotest.ErrReader(readErr), &out, newLibrary(defaultBooks(), defaultMembers()))
	if !errors.Is(err, readErr) {
		t.Fatalf("run error = %v, want %v", err, readErr)
	}
	if strings.Contains(out.String(), "tạm biệt") {
		t.Errorf("printed goodbye after read error: %q", out.String())
	}
}
