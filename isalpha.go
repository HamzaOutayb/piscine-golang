package piscine

func IsAlpha(s string) bool {
	for _, k := range s {
		if (k < '0') || (k > '9' && k < 'A') || (k > 'Z' && k < 'a') || (k > 'z') {
			return false
		}
	}
	return true
}
