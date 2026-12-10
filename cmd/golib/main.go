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

func main() {
	methodDemo(os.Stdout)
	typeDemo(os.Stdout)
	shelfDemo(os.Stdout)
	fmt.Println(banner("0.1"))
	if err := run(os.Stdin, os.Stdout, newLibrary(defaultBooks(), defaultMembers())); err != nil {
		fmt.Fprintln(os.Stderr, "lỗi đọc dữ liệu:", err)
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
		switch cmd {
		case "quit":
			break loop
		case "list":
			books := lib.snapshot()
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
		case "member":
			if len(args) != 1 {
				fmt.Fprintln(out, "cách dùng: member <id>")
				continue
			}
			showMember(out, lib, args[0])
		case "borrow", "return":
			if len(args) != 1 {
				fmt.Fprintf(out, "cách dùng: %s <isbn>\n", cmd)
				continue
			}
			b, ok := lib.books.Get(args[0])
			if !ok {
				fmt.Fprintf(out, "không tìm thấy: %s\n", args[0])
				continue
			}
			if cmd == "borrow" {
				borrow(out, &b)
			} else {
				giveBack(out, &b)
			}
			lib.books.Put(b.ISBN, b)
		default:
			fmt.Fprintf(out, "lệnh không hợp lệ: %q\n", cmd)
		}
	}
	if err := sc.Err(); err != nil {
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

func borrow(out io.Writer, b *catalog.Book) {
	if !catalog.Borrow(&b.Available) {
		fmt.Fprintf(out, "hết sách: %s\n", b.Title)
		return
	}
	fmt.Fprintf(out, "đã mượn: %s, còn %d/%d\n", b.Title, b.Available, b.Copies)
}

func giveBack(out io.Writer, b *catalog.Book) {
	if b.Available >= b.Copies {
		fmt.Fprintf(out, "không có bản nào đang mượn: %s\n", b.Title)
		return
	}
	catalog.Return(&b.Available, b.Copies)
	fmt.Fprintf(out, "đã trả: %s, còn %d/%d\n", b.Title, b.Available, b.Copies)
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
