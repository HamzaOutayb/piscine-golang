package piscine

func Any(f func(string) bool, a []string) bool {
	var m bool
	for i := 0; i < len(a); i++ {
		if a[i] <= '9' && a[i] >= '0' {
			return true
		}
	}
	return false
}
