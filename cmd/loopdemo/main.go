package main

import "fmt"

func main() {
	var funcs []func() int
	for i := range 3 {
		funcs = append(funcs, func() int { return i })
	}
	fmt.Println(funcs[0](), funcs[1](), funcs[2]())
}
