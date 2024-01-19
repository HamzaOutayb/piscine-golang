package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	for _, a := range os.Args[1:] {
		for _, b := range a {
			z01.PrintRune(b)
		}
		z01.PrintRune('\n')
	}
}
