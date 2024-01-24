package piscine

import "github.com/01-edu/z01"

func JumpOver(str string) string {
	var m string
	for i := 2; i < len(str); i += 3 {
		m = m + string(str[i])
	}
	z01.PrintRune('\n')
	return m
}
