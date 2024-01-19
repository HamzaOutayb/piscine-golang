package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	k := os.Args
	for i, v := range k[0] {
		if i > 1 {
			z01.PrintRune(v)
		}
	}
	z01.PrintRune('\n')
}
