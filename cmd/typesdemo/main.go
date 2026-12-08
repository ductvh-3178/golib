package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	fmt.Println(7/2, 7%2, 7.0/2)

	name := "Dế Mèn"
	fmt.Println(len(name), utf8.RuneCountInString(name))

	var counter int8 = 127
	counter++
	fmt.Println(counter)

	big := 200
	small := int8(big)
	fmt.Println(small)

	days := 3
	rate := 5000.0
	fee := float64(days) * rate
	fmt.Println(fee)
}
