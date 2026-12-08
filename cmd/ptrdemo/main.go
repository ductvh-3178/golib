package main

import (
	"flag"
	"fmt"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func newCounter() *int {
	n := 0
	return &n
}

func main() {
	derefNil := flag.Bool("nil", false, "dereference a nil *int to observe the runtime panic")
	flag.Parse()

	c := newCounter()
	*c++
	*c++
	fmt.Println("counter:", *c)

	fee := new(catalog.LateFee(3))
	*fee += 5000
	fmt.Println(*fee)

	if *derefNil {
		var p *int
		fmt.Println(*p)
	}
}
