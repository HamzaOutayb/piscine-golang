package piscine

func Map(f func(int) bool, a []int) []bool {
	r := []bool{}
	for _, i := range a {
		f(a[i-1])
		r = append(r, f(a[i-1]))
	}
	return r
}
