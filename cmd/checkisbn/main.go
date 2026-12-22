//go:build ignore

// Needs github.com/ductvh-3178/isbn, which is not published: run it inside a
// go.work that has the module, with go run cmd/checkisbn/main.go.
package main

import (
	"fmt"

	"github.com/ductvh-3178/isbn"
)

func main() {
	fmt.Println(isbn.Valid("9786041234567"))
	fmt.Println(isbn.Valid("123"))
}
