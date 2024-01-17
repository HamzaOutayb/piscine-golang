package piscine

func IsPrintable(s string) bool {
	for _, a := range s {
		if 32 > a || 126 < a {
			return false
		}
	}
	return true
}
