package main

import ( 

		"fmt"
		"github.com/01-edu/z01"

		)

func JumpOver(str string) string {
	var m string
	for i := 2; i < len(str); i += 3 {
		m = m + string(str[i])
	}
	z01.PrintRune('\n')
	return m
}

func main() {
	fmt.Print(JumpOver("1010101010"))
	fmt.Print(JumpOver(""))
	fmt.Print(JumpOver("t w e l v e"))
	fmt.Print(JumpOver("12"))
}
