package piscine

func Map(f func(int) bool, a []int) []bool {
	r := []bool{}
	for i := 0; i < len(a); i++ {
		r = append(r, f(a[i]))
	}
	return r
}
