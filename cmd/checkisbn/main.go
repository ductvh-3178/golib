package main

import (
	"fmt"

	"github.com/ductvh-3178/isbn"
)

func main() {
	fmt.Println(isbn.Valid("9786041234567"))
	fmt.Println(isbn.Valid("123"))
}
