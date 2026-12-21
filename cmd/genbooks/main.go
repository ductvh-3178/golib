// Command genbooks writes a JSON array of generated books for POST /books/import.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

type book struct {
	ISBN   string `json:"isbn"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
	Genre  string `json:"genre"`
	Copies int    `json:"copies"`
}

var (
	authors = []string{"Tô Hoài", "Nam Cao", "Vũ Trọng Phụng", "Ngô Tất Tố", "Nguyễn Du"}
	genres  = []string{"fiction", "science", "history", "tech"}
)

func main() {
	n := flag.Int("n", 100_000, "số sách")
	out := flag.String("o", "books_100k.json", "file kết quả")
	flag.Parse()
	if err := writeFile(*out, *n); err != nil {
		fmt.Fprintln(os.Stderr, "genbooks:", err)
		os.Exit(1)
	}
	info, err := os.Stat(*out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "genbooks:", err)
		os.Exit(1)
	}
	fmt.Printf("đã ghi %d sách vào %s (%.1f MiB)\n", *n, *out, float64(info.Size())/(1<<20))
}

func writeFile(path string, n int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := writeBooks(f, n); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// writeBooks writes n books with distinct ISBNs 978 followed by the book's
// number in 10 digits, one object per line.
func writeBooks(w io.Writer, n int) error {
	bw := bufio.NewWriter(w)
	enc := json.NewEncoder(bw)
	bw.WriteString("[\n")
	for i := 1; i <= n; i++ {
		if i > 1 {
			bw.WriteString(",")
		}
		b := book{
			ISBN:   fmt.Sprintf("978%010d", i),
			Title:  fmt.Sprintf("Sách số %d", i),
			Author: authors[i%len(authors)],
			Year:   1950 + i%75,
			Genre:  genres[i%len(genres)],
			Copies: 1 + i%3,
		}
		if err := enc.Encode(b); err != nil {
			return err
		}
	}
	bw.WriteString("]\n")
	return bw.Flush()
}
