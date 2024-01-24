package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	r := true
	r3 := true
	for i := 0; i < len(a); i++ {
		if f(a[i], a[i+1]) > 0 {
			return false
		}
	}
	for j := len(a); j > 0; j-- {
		if f(a[j], a[j+1]) < 0 {
			return false
		}
	}
	return r || r3
}
