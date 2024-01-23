package piscine

func Map(f func(int) bool, a []int) []bool {
	for _, i := range a {
		f(a[i])
	}
}
