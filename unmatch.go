package piscine

func Unmatch(a []int) int {
	for i, c := range a {
		count := 1
		for ii, ch := range a {
			if c == ch && i != ii {
				count++
			}
		}
		if count%2 != 0 {
			return c
		}
	}
	return -1
}
