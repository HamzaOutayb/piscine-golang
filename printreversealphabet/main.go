package main

import "github.com/01-edu/z01"

func main() {
	k := 'z'
	for k >= 'a' {
		z01.PrintRune(k)
		k--
	}
	z01.PrintRune('\n')
}
