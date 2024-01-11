package main

import "github.com/01-edu/z01"

func main() {
	h := '0'

	for h <= '9' {

		z01.PrintRune(h)

		h++
	}

	z01.PrintRune('\n')
}
