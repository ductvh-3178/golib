package main

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

const (
	dayLayout  = "02/01/2006"
	timeLayout = "15:04"
)

func loan(out io.Writer, lib *library, cmd string, args []string) {
	args, rawDate, err := takeDateFlag(args)
	if err != nil || len(args) != 2 {
		fmt.Fprintf(out, "cách dùng: %s <mã sách> <mã bạn đọc> [--date YYYY-MM-DD]\n", cmd)
		return
	}
	at, err := loanTime(lib, rawDate)
	if err != nil {
		fmt.Fprintf(out, "ngày không hợp lệ: %v\n", err)
		return
	}
	bookID, err1 := strconv.Atoi(args[0])
	memberID, err2 := strconv.Atoi(args[1])
	if err := errors.Join(err1, err2); err != nil {
		fmt.Fprintf(out, "mã không hợp lệ: %s %s\n", args[0], args[1])
		return
	}
	if _, ok := lib.members.Get(memberID); !ok {
		fmt.Fprintf(out, "không tìm thấy bạn đọc: %d\n", memberID)
		return
	}

	op, verb := lib.loans.BorrowAt, "đã mượn"
	if cmd == "return" {
		op, verb = lib.loans.ReturnAt, "đã trả"
	}
	l, err := op(bookID, memberID, at)
	if err != nil {
		err = fmt.Errorf("cli: %w", err)
		fmt.Fprintln(out, loanMessage(err))
		if le, ok := errors.AsType[*catalog.LoanError](err); ok {
			fmt.Fprintf(out, "thao tác %s sách %d thất bại: %v\n", le.Op, le.BookID, err)
		}
		return
	}
	b, _ := lib.books.Get(bookID)
	fmt.Fprintf(out, "%s: %s, còn %d/%d\n", verb, b.Title, b.Available, b.Copies)
	fmt.Fprintln(out, loanSlip(l))
}

// takeDateFlag pulls "--date V" or "--date=V" out of args, wherever it sits.
func takeDateFlag(args []string) (rest []string, date string, err error) {
	found := false
	for i := 0; i < len(args); i++ {
		v, ok := strings.CutPrefix(args[i], "--date=")
		if !ok && args[i] == "--date" {
			v = ""
			if i+1 < len(args) {
				i++
				v = args[i]
			}
			ok = true
		}
		if !ok {
			rest = append(rest, args[i])
			continue
		}
		if v == "" {
			return nil, "", errors.New("--date thiếu giá trị")
		}
		if found {
			return nil, "", errors.New("--date lặp lại")
		}
		date, found = v, true
	}
	return rest, date, nil
}

func loanTime(lib *library, rawDate string) (time.Time, error) {
	if rawDate == "" {
		return lib.now(), nil
	}
	return time.ParseInLocation(time.DateOnly, rawDate, catalog.VN)
}

func loanSlip(l catalog.Loan) string {
	borrowed := l.BorrowedAt.In(catalog.VN)
	slip := fmt.Sprintf("phiếu #%d: mượn %s lúc %s, hạn trả %s",
		l.ID, borrowed.Format(dayLayout), borrowed.Format(timeLayout), l.DueAt.In(catalog.VN).Format(dayLayout))
	if !l.IsReturned() {
		return slip
	}
	returned := l.ReturnedAt.In(catalog.VN)
	days := l.LateDays(*l.ReturnedAt)
	return fmt.Sprintf("%s; trả %s lúc %s, trễ %d ngày, phí %d đ",
		slip, returned.Format(dayLayout), returned.Format(timeLayout), days, catalog.LateFee(days))
}

func printOverdue(out io.Writer, lib *library) {
	now := lib.now()
	late := lib.loans.Overdue(now)
	if len(late) == 0 {
		fmt.Fprintf(out, "không có phiếu quá hạn tính đến %s\n", now.In(catalog.VN).Format(dayLayout))
		return
	}
	for _, l := range late {
		b, _ := lib.books.Get(l.BookID)
		fmt.Fprintf(out, "phiếu #%d: %s, bạn đọc %d, hạn %s, trễ %d ngày\n",
			l.ID, b.Title, l.MemberID, l.DueAt.In(catalog.VN).Format(dayLayout), l.LateDays(now))
	}
}

func loanMessage(err error) string {
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return "Không tìm thấy sách"
	case errors.Is(err, catalog.ErrNoCopies):
		return "Sách đã hết bản"
	case errors.Is(err, catalog.ErrLimitReached):
		return fmt.Sprintf("Bạn đọc đã mượn tối đa %d cuốn", catalog.MaxLoans)
	case errors.Is(err, catalog.ErrNotBorrowed):
		return "Bạn đọc không mượn cuốn này"
	default:
		return "Lỗi: " + err.Error()
	}
}
