package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	m := os.Args[1:]
	for i := len(m) - 1; i >= 0; i-- {
		for _, k := range m[i] {
			z01.PrintRune(k)
		}
		z01.PrintRune('\n')
	}
}
