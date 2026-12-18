package main

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/ductvh-3178/golib/internal/catalog"
)

const dataDir = "data"

func main() {
	if len(os.Args) > 1 {
		os.Exit(runCommand(os.Args[1], os.Args[2:], os.Stdout, os.Stderr))
	}
	lib, err := openLibrary(dataDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	methodDemo(os.Stdout)
	typeDemo(os.Stdout)
	shelfDemo(os.Stdout)
	validateDemo(os.Stdout)
	importDemo(os.Stdout)
	trapDemo(os.Stdout)
	fmt.Println(banner("0.1"))
	if err := run(os.Stdin, os.Stdout, lib); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(in io.Reader, out io.Writer, lib *library) error {
	sc := bufio.NewScanner(in)
loop:
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 0 {
			continue
		}
		cmd, args := fields[0], fields[1:]
		rest := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(sc.Text()), cmd))
		switch cmd {
		case "quit":
			break loop
		case "add":
			addBook(out, lib, rest)
		case "import":
			if rest == "" {
				fmt.Fprintln(out, errImportUsage)
				continue
			}
			if err := importFromData(out, lib, rest); err != nil {
				fmt.Fprintln(out, err)
			}
		case "list":
			books := lib.snapshot()
			if len(books) == 0 {
				fmt.Fprintln(out, "catalog rỗng")
			}
			for n, title := range catalog.Indexed(books) {
				b := books[n-1]
				fmt.Fprintf(out, "%d. %s [%s] còn %d/%d\n", n, title, b.ISBN, b.Available, b.Copies)
			}
		case "shelf":
			for b := range catalog.OnShelfSeq(lib.snapshot()) {
				fmt.Fprintf(out, "%s [%s] còn %d/%d\n", b.Title, b.ISBN, b.Available, b.Copies)
			}
		case "titles":
			onShelf := catalog.Filter(lib.snapshot(), func(b catalog.Book) bool { return b.Available > 0 })
			for _, title := range catalog.Map(onShelf, func(b catalog.Book) string { return b.Title }) {
				fmt.Fprintln(out, title)
			}
		case "newest":
			years := catalog.Map(lib.snapshot(), func(b catalog.Book) int { return b.Year })
			if year, ok := catalog.MaxOf(years); ok {
				fmt.Fprintf(out, "năm xuất bản mới nhất: %d\n", year)
			} else {
				fmt.Fprintln(out, "kho chưa có sách")
			}
		case "fees":
			printFeeTable(out)
		case "report":
			printGenreReport(out, lib.snapshot())
			path, err := lib.saveReport()
			if err != nil {
				fmt.Fprintln(out, err)
				continue
			}
			fmt.Fprintf(out, "đã ghi %s (%d sách)\n", path, len(lib.snapshot()))
		case "member":
			if len(args) != 1 {
				fmt.Fprintln(out, "cách dùng: member <id>")
				continue
			}
			showMember(out, lib, args[0])
		case "borrow", "return":
			loan(out, lib, cmd, args)
		case "overdue":
			printOverdue(out, lib)
		default:
			fmt.Fprintf(out, "lệnh không hợp lệ: %q\n", cmd)
		}
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("lỗi đọc lệnh: %w", err)
	}
	if err := lib.save(); err != nil {
		return err
	}
	fmt.Fprintln(out, "tạm biệt")
	return nil
}

func showMember(out io.Writer, lib *library, rawID string) {
	id, err := strconv.Atoi(rawID)
	if err != nil {
		fmt.Fprintf(out, "mã bạn đọc không hợp lệ: %q\n", rawID)
		return
	}
	m, ok := lib.members.Get(id)
	if !ok {
		fmt.Fprintf(out, "không tìm thấy bạn đọc: %d\n", id)
		return
	}
	fmt.Fprintf(out, "%d. %s\n", m.ID, m.Name)
}

func printGenreReport(out io.Writer, books []catalog.Book) {
	c := catalog.NewCatalog()
	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Fprintln(out, "lỗi báo cáo:", err)
			return
		}
	}
	if c.Len() == 0 {
		fmt.Fprintln(out, "kho chưa có sách")
		return
	}
	counts := c.CountByGenre()
	for _, g := range slices.Sorted(maps.Keys(counts)) {
		fmt.Fprintf(out, "%v: %d\n", g, counts[g])
	}
}

func printFeeTable(out io.Writer) {
	for d := range 26 {
		if d%5 != 0 {
			continue
		}
		fmt.Fprintf(out, "%d ngày: %d đ\n", d, catalog.LateFee(d))
	}
}
