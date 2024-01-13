package piscine

func BasicAtoi(s string) int {
	x := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || '9' < s[i] {
			return 0
		}
		z := s[i] - '0'
		x = x*10 + int(z)
	}

	return x
}
