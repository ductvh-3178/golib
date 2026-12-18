package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
	"github.com/ductvh-3178/golib/internal/remind"
)

const dueSoonWithin = 48 * time.Hour

// parseFlags reads the REPL's flags and reports bad ones, with usage, to
// errOut. A zero remindEvery means no reminders.
func parseFlags(args []string, errOut io.Writer) (remindEvery time.Duration, err error) {
	fs := flag.NewFlagSet("golib", flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.Func("remind-every", "nhắc phiếu sắp đến hạn theo chu kỳ, ví dụ 2s, 30m, 1h", func(s string) error {
		d, err := time.ParseDuration(s)
		if err != nil {
			return err
		}
		if d <= 0 {
			return errors.New("chu kỳ phải lớn hơn 0")
		}
		remindEvery = d
		return nil
	})
	if err := fs.Parse(args); err != nil {
		return 0, err
	}
	if fs.NArg() > 0 {
		err := errors.New("tham số thừa: " + fs.Arg(0))
		fmt.Fprintln(errOut, err)
		fs.Usage()
		return 0, err
	}
	return remindEvery, nil
}

// remindDueSoon logs every open loan whose last day ends within dueSoonWithin.
func (l *library) remindDueSoon(log *slog.Logger, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, loan := range l.loans.OpenLoans() {
		endOfDueDay := loan.DueAt.AddDate(0, 0, 1)
		if !remind.DueSoon(endOfDueDay, now, dueSoonWithin) {
			continue
		}
		b, _ := l.books.Get(loan.BookID)
		log.Info("sắp đến hạn",
			"loan", loan.ID,
			"book", b.Title,
			"member", loan.MemberID,
			"due", loan.DueAt.In(catalog.VN).Format(dayLayout),
			"left", endOfDueDay.Sub(now).Round(time.Minute))
	}
}
