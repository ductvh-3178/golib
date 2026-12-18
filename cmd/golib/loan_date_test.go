package main

import "testing"

func TestLoanDates(t *testing.T) {
	cases := []struct {
		name, script, want string
	}{
		{
			"borrow and return late with --date",
			"borrow 1 1 --date 2026-10-08\nreturn 1 1 --date 2026-10-25\nquit\n",
			"đã mượn: Dế Mèn phiêu lưu ký, còn 1/2\n" +
				"phiếu #1: mượn 08/10/2026 lúc 00:00, hạn trả 22/10/2026\n" +
				"đã trả: Dế Mèn phiêu lưu ký, còn 2/2\n" +
				"phiếu #1: mượn 08/10/2026 lúc 00:00, hạn trả 22/10/2026; trả 25/10/2026 lúc 00:00, trễ 3 ngày, phí 15000 đ\n" +
				"tạm biệt\n",
		},
		{
			"bad date changes nothing and the loan stays open",
			"borrow 1 1 --date 2026-10-08\nreturn 1 1 --date 2026-13-01\nlist\noverdue\nquit\n",
			"đã mượn: Dế Mèn phiêu lưu ký, còn 1/2\n" +
				"phiếu #1: mượn 08/10/2026 lúc 00:00, hạn trả 22/10/2026\n" +
				"ngày không hợp lệ: parsing time \"2026-13-01\": month out of range\n" +
				"1. Dế Mèn phiêu lưu ký [9786041000001] còn 1/2\n" +
				"2. Vũ trụ [9786041000002] còn 0/1\n" +
				"3. Số Đỏ [9786041000003] còn 1/3\n" +
				"4. Đại Việt sử ký [9786041000004] còn 1/1\n" +
				"5. Go [9786041000005] còn 2/2\n" +
				"không có phiếu quá hạn tính đến 08/10/2026\n" +
				"tạm biệt\n",
		},
		{
			"bad date on borrow takes no copy",
			"borrow 1 1 --date 08/10/2026\nborrow 1 1 --date=2026-02-30\nlist\nquit\n",
			"ngày không hợp lệ: parsing time \"08/10/2026\" as \"2006-01-02\": cannot parse \"08/10/2026\" as \"2006\"\n" +
				"ngày không hợp lệ: parsing time \"2026-02-30\": day out of range\n" +
				"1. Dế Mèn phiêu lưu ký [9786041000001] còn 2/2\n" +
				"2. Vũ trụ [9786041000002] còn 0/1\n" +
				"3. Số Đỏ [9786041000003] còn 1/3\n" +
				"4. Đại Việt sử ký [9786041000004] còn 1/1\n" +
				"5. Go [9786041000005] còn 2/2\n" +
				"tạm biệt\n",
		},
		{
			"flag may come first, joined with =",
			"borrow --date=2026-10-08 3 2\nquit\n",
			"đã mượn: Số Đỏ, còn 0/3\n" +
				"phiếu #1: mượn 08/10/2026 lúc 00:00, hạn trả 22/10/2026\n" +
				"tạm biệt\n",
		},
		{
			"malformed flag prints usage",
			"borrow 1 1 --date\nborrow 1 1 --date=\nborrow 1 1 --date 2026-10-01 --date 2026-10-02\nquit\n",
			"cách dùng: borrow <mã sách> <mã bạn đọc> [--date YYYY-MM-DD]\n" +
				"cách dùng: borrow <mã sách> <mã bạn đọc> [--date YYYY-MM-DD]\n" +
				"cách dùng: borrow <mã sách> <mã bạn đọc> [--date YYYY-MM-DD]\n" +
				"tạm biệt\n",
		},
		{
			"overdue lists open loans past due as of today",
			"borrow 1 1 --date 2026-09-20\nborrow 3 2 --date 2026-09-23\nborrow 5 1 --date 2026-09-30\n" +
				"borrow 4 2 --date 2026-09-21\nreturn 4 2 --date 2026-10-07\noverdue\nquit\n",
			"đã mượn: Dế Mèn phiêu lưu ký, còn 1/2\n" +
				"phiếu #1: mượn 20/09/2026 lúc 00:00, hạn trả 04/10/2026\n" +
				"đã mượn: Số Đỏ, còn 0/3\n" +
				"phiếu #2: mượn 23/09/2026 lúc 00:00, hạn trả 07/10/2026\n" +
				"đã mượn: Go, còn 1/2\n" +
				"phiếu #3: mượn 30/09/2026 lúc 00:00, hạn trả 14/10/2026\n" +
				"đã mượn: Đại Việt sử ký, còn 0/1\n" +
				"phiếu #4: mượn 21/09/2026 lúc 00:00, hạn trả 05/10/2026\n" +
				"đã trả: Đại Việt sử ký, còn 1/1\n" +
				"phiếu #4: mượn 21/09/2026 lúc 00:00, hạn trả 05/10/2026; trả 07/10/2026 lúc 00:00, trễ 2 ngày, phí 10000 đ\n" +
				"phiếu #1: Dế Mèn phiêu lưu ký, bạn đọc 1, hạn 04/10/2026, trễ 4 ngày\n" +
				"phiếu #2: Số Đỏ, bạn đọc 2, hạn 07/10/2026, trễ 1 ngày\n" +
				"tạm biệt\n",
		},
		{
			"without --date the clock is used",
			"borrow 1 1\nreturn 1 1\nquit\n",
			"đã mượn: Dế Mèn phiêu lưu ký, còn 1/2\n" +
				"phiếu #1: mượn 08/10/2026 lúc 09:30, hạn trả 22/10/2026\n" +
				"đã trả: Dế Mèn phiêu lưu ký, còn 2/2\n" +
				"phiếu #1: mượn 08/10/2026 lúc 09:30, hạn trả 22/10/2026; trả 08/10/2026 lúc 09:30, trễ 0 ngày, phí 0 đ\n" +
				"tạm biệt\n",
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
