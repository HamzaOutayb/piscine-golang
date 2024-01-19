package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	m := len(os.Args[1:])
	for i := m - 1; i >= 0; i-- {
		for _, k := range os.Args[1:][i] {
			z01.PrintRune(k)
		}
		z01.PrintRune('\n')
	}
}
