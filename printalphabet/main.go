package main

import "github.com/01-edu/z01"

func main() {
	k := 'a'
	for k <= 'z' {
		z01.PrintRune(k)
		k++
	}

	z01.PrintRune('\n')
}
