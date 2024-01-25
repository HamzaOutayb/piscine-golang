package piscine

func ReverseMenuIndex(menu []string) []string {
	r := make([]string, len(menu))
	j := 0
	for i := len(menu) - 1; i >= 0; i-- {
		r[j] = menu[i]
		j++
	}
	return r
}
