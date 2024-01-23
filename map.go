package piscine

func Map(f func(int) bool, a []int) []bool {
	r := []bool{}
	for _, i := range a {
		f(a[i])
		r = append(r, f(a[i]))
	}
	return r
}
