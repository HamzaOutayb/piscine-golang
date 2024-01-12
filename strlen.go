package main

import "fmt"

func StrRev(s string) string {
	d := 0
	var h string

	for range s{
		d++
	}

	for i := d - 1; i >= 0; i--{
		h = h + string(s[i])
	}

	return h
}

func main() {
	s := "Hello World!"
	s = StrRev(s)
	fmt.Println(s)
}

