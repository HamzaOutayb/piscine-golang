package piscine

func CountIf(f func(string) bool, tab []string) int {
	count := 0
	for i := 0; i < len(a); i++ {
		if f(a[i]) == true {
			count = count + 1
		}
	}
	return count
}
