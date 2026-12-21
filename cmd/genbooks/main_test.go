package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestWriteBooks(t *testing.T) {
	for _, n := range []int{0, 1, 3} {
		var buf bytes.Buffer
		if err := writeBooks(&buf, n); err != nil {
			t.Fatal(err)
		}
		var books []book
		if err := json.Unmarshal(buf.Bytes(), &books); err != nil {
			t.Fatalf("n=%d: output is not a JSON array: %v\n%s", n, err, buf.String())
		}
		seen := map[string]bool{}
		for _, b := range books {
			if len(b.ISBN) != 13 || seen[b.ISBN] || b.Title == "" || b.Copies < 1 {
				t.Errorf("n=%d: bad book %+v", n, b)
			}
			seen[b.ISBN] = true
		}
		if len(books) != n {
			t.Errorf("n=%d: wrote %d books", n, len(books))
		}
	}
}
