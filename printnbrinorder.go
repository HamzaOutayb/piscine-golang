package main

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	if n == 0 {
		z01.PrintRune(48)
	}
	c := []int{}
	for i := 0; i < n; i++ {
		c = append(c, n%10)
		n /= 10
	}
	for i := 0; i < len(c); i++ {
		for j := i + 1; j < len(c); j++ {
			if c[i] > c[j] {
				k := c[i]
				c[i] = c[j]
				c[j] = k
			}
		}
	}
	for _, m := range c {
		z01.PrintRune(rune(m + 48))
	}
}

func main() {
	PrintNbrInOrder(321)
	PrintNbrInOrder(0)
	PrintNbrInOrder(321)
}
