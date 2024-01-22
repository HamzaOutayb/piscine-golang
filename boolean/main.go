package main

import 
(
	 "github.com/01-edu/z01"
	 	"os"
)

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func isEven(nbr int) bool {
	if nbr%2 == 0 {
		return true
	} else {
		return false
	}
}

func main() {
	r := os.Args[1:] 
	lengthOfArg := len(r)
	what := isEven(lengthOfArg)

	if what == true {
		printStr("I have an even number of arguments ")
	} else {
		printStr("I have an odd number of arguments ")
	}
}
