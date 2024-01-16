package piscine

func NRune(s string, n int) rune {
	str := []rune(s)
	if 0 < n && n <= len(s) {
		return rune(str[n-1])
	}
	return 0
}
