package main

import (
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func loan(out io.Writer, lib *library, cmd string, args []string) {
	if len(args) != 2 {
		fmt.Fprintf(out, "cách dùng: %s <mã sách> <mã bạn đọc>\n", cmd)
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

	op, verb := lib.books.Borrow, "đã mượn"
	if cmd == "return" {
		op, verb = lib.books.Return, "đã trả"
	}
	if err := op(bookID, memberID); err != nil {
		err = fmt.Errorf("cli: %w", err)
		fmt.Fprintln(out, loanMessage(err))
		if le, ok := errors.AsType[*catalog.LoanError](err); ok {
			fmt.Fprintf(out, "thao tác %s sách %d thất bại: %v\n", le.Op, le.BookID, err)
		}
		return
	}
	b, _ := lib.books.Book(bookID)
	fmt.Fprintf(out, "%s: %s, còn %d/%d\n", verb, b.Title, b.Available, b.Copies)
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
