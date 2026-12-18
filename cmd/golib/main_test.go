package main

import (
	"errors"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

var testNow = time.Date(2026, time.October, 8, 9, 30, 0, 0, catalog.VN)

func runScript(t *testing.T, script string) string {
	t.Helper()
	var out strings.Builder
	dir := t.TempDir()
	lib := newLibrary(dir, defaultBooks(), defaultMembers())
	lib.now = func() time.Time { return testNow }
	if err := run(t.Context(), strings.NewReader(script), &out, lib); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	return strings.ReplaceAll(out.String(), dir, "data")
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
			"borrow 3 1\nborrow 3 2\nquit\n",
			"đã mượn: Số Đỏ, còn 0/3\nphiếu #1: mượn 08/10/2026 lúc 09:30, hạn trả 22/10/2026\nSách đã hết bản\n" +
				"thao tác borrow sách 3 thất bại: cli: borrow member=2 book=3: no copies available\ntạm biệt\n",
		},
		{
			"return needs an active loan by that member",
			"borrow 1 1\nreturn 1 2\nreturn 1 1\nreturn 1 1\nquit\n",
			"đã mượn: Dế Mèn phiêu lưu ký, còn 1/2\nphiếu #1: mượn 08/10/2026 lúc 09:30, hạn trả 22/10/2026\n" +
				"Bạn đọc không mượn cuốn này\n" +
				"thao tác return sách 1 thất bại: cli: return member=2 book=1: book not borrowed by this member\n" +
				"đã trả: Dế Mèn phiêu lưu ký, còn 2/2\nphiếu #1: mượn 08/10/2026 lúc 09:30, hạn trả 22/10/2026; trả 08/10/2026 lúc 09:30, trễ 0 ngày, phí 0 đ\n" +
				"Bạn đọc không mượn cuốn này\n" +
				"thao tác return sách 1 thất bại: cli: return member=1 book=1: book not borrowed by this member\ntạm biệt\n",
		},
		{
			"unknown book",
			"borrow 99 1\nreturn 99 1\nquit\n",
			"Không tìm thấy sách\n" +
				"thao tác borrow sách 99 thất bại: cli: borrow member=1 book=99: book not found\n" +
				"Không tìm thấy sách\n" +
				"thao tác return sách 99 thất bại: cli: return member=1 book=99: book not found\ntạm biệt\n",
		},
		{
			"wrong argument count or non-numeric ids",
			"borrow\nreturn 1\nborrow 1 2 3\nborrow x 1\nquit\n",
			"cách dùng: borrow <mã sách> <mã bạn đọc> [--date YYYY-MM-DD]\n" +
				"cách dùng: return <mã sách> <mã bạn đọc> [--date YYYY-MM-DD]\n" +
				"cách dùng: borrow <mã sách> <mã bạn đọc> [--date YYYY-MM-DD]\n" +
				"mã không hợp lệ: x 1\ntạm biệt\n",
		},
		{
			"unknown member",
			"borrow 1 9\nquit\n",
			"không tìm thấy bạn đọc: 9\ntạm biệt\n",
		},
		{
			"member limit of three books",
			"borrow 1 1\nborrow 5 1\nborrow 5 1\nborrow 4 1\nborrow 4 2\nquit\n",
			"đã mượn: Dế Mèn phiêu lưu ký, còn 1/2\nphiếu #1: mượn 08/10/2026 lúc 09:30, hạn trả 22/10/2026\n" +
				"đã mượn: Go, còn 1/2\nphiếu #2: mượn 08/10/2026 lúc 09:30, hạn trả 22/10/2026\n" +
				"đã mượn: Go, còn 0/2\nphiếu #3: mượn 08/10/2026 lúc 09:30, hạn trả 22/10/2026\n" +
				"Bạn đọc đã mượn tối đa 3 cuốn\n" +
				"thao tác borrow sách 4 thất bại: cli: borrow member=1 book=4: loan limit of 3 books reached\n" +
				"đã mượn: Đại Việt sử ký, còn 0/1\nphiếu #4: mượn 08/10/2026 lúc 09:30, hạn trả 22/10/2026\ntạm biệt\n",
		},
		{
			"shelf skips books with nothing available",
			"borrow 3 1\nshelf\nquit\n",
			"đã mượn: Số Đỏ, còn 0/3\nphiếu #1: mượn 08/10/2026 lúc 09:30, hạn trả 22/10/2026\n" +
				"Dế Mèn phiêu lưu ký [9786041000001] còn 2/2\n" +
				"Đại Việt sử ký [9786041000004] còn 1/1\n" +
				"Go [9786041000005] còn 2/2\n" +
				"tạm biệt\n",
		},
		{
			"borrow persists across commands",
			"borrow 1 1\nborrow 1 2\nborrow 1 1\nlist\nquit\n",
			"đã mượn: Dế Mèn phiêu lưu ký, còn 1/2\nphiếu #1: mượn 08/10/2026 lúc 09:30, hạn trả 22/10/2026\n" +
				"đã mượn: Dế Mèn phiêu lưu ký, còn 0/2\nphiếu #2: mượn 08/10/2026 lúc 09:30, hạn trả 22/10/2026\n" +
				"Sách đã hết bản\n" +
				"thao tác borrow sách 1 thất bại: cli: borrow member=1 book=1: no copies available\n" +
				"1. Dế Mèn phiêu lưu ký [9786041000001] còn 0/2\n" +
				"2. Vũ trụ [9786041000002] còn 0/1\n" +
				"3. Số Đỏ [9786041000003] còn 1/3\n" +
				"4. Đại Việt sử ký [9786041000004] còn 1/1\n" +
				"5. Go [9786041000005] còn 2/2\n" +
				"tạm biệt\n",
		},
		{
			"titles lists books on shelf",
			"titles\nborrow 3 1\ntitles\nquit\n",
			"Dế Mèn phiêu lưu ký\nSố Đỏ\nĐại Việt sử ký\nGo\n" +
				"đã mượn: Số Đỏ, còn 0/3\nphiếu #1: mượn 08/10/2026 lúc 09:30, hạn trả 22/10/2026\n" +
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
			"Fiction: 2\nScience: 1\nHistory: 1\nTech: 1\nđã ghi data/report.txt (5 sách)\ntạm biệt\n",
		},
		{
			"report is stable across runs",
			"report\nreport\nquit\n",
			"Fiction: 2\nScience: 1\nHistory: 1\nTech: 1\nđã ghi data/report.txt (5 sách)\n" +
				"Fiction: 2\nScience: 1\nHistory: 1\nTech: 1\nđã ghi data/report.txt (5 sách)\ntạm biệt\n",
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
			"\n   \n\t\n  borrow   1   1  \nquit\n",
			"đã mượn: Dế Mèn phiêu lưu ký, còn 1/2\nphiếu #1: mượn 08/10/2026 lúc 09:30, hạn trả 22/10/2026\ntạm biệt\n",
		},
		{
			"lines after quit are ignored",
			"quit\nlist\n",
			"tạm biệt\n",
		},
		{
			"end of input without quit",
			"borrow 1 1",
			"đã mượn: Dế Mèn phiêu lưu ký, còn 1/2\nphiếu #1: mượn 08/10/2026 lúc 09:30, hạn trả 22/10/2026\ntạm biệt\n",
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

func TestRunOnEmptyLibrary(t *testing.T) {
	var out strings.Builder
	dir := t.TempDir()
	if err := run(t.Context(), strings.NewReader("newest\ntitles\nlist\nreport\n"), &out, newLibrary(dir, nil, nil)); err != nil {
		t.Fatal(err)
	}
	want := "kho chưa có sách\ncatalog rỗng\nkho chưa có sách\nđã ghi data/report.txt (0 sách)\ntạm biệt\n"
	if got := strings.ReplaceAll(out.String(), dir, "data"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRunReportsReadError(t *testing.T) {
	readErr := errors.New("disk gone")
	var out strings.Builder
	err := run(t.Context(), iotest.ErrReader(readErr), &out, newLibrary(t.TempDir(), defaultBooks(), defaultMembers()))
	if !errors.Is(err, readErr) {
		t.Fatalf("run error = %v, want %v", err, readErr)
	}
	if strings.Contains(out.String(), "tạm biệt") {
		t.Errorf("printed goodbye after read error: %q", out.String())
	}
}
