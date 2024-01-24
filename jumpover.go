package main

import "github.com/01-edu/z01"

func JumpOver(str string) string {
	var m string
	for i := 2; i < len(str); i+=3 {
		m += string(str[i],'\n')
	}
	return m
}
