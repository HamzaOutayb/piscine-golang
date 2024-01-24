package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	r := true
	r3 := true
	for i := 0; i < len(a); i++ {
		if f(a[i], a[j]) > 0 {
			return r
		}
	}
	for i := len(a); i > 0; i++ {
		if f(a[i], a[j]) < 0 {
			return r3
		}
	}
	return r || r3
}
