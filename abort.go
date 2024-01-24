package piscine

func Abort(a, b, c, d, e int) int {
	r := 0
	m := []int{a, b, c, d, e}
	k := (len(m) - 1) / 2
	for i := 0; i < len(m)-1; i++ {
		for j := i + 1; j < len(m); j++ {
			if m[i] > m[j] {
				c := m[i]
				m[i] = m[j]
				m[j] = c
			}
		}
		if i == k {
			r = m[i]
		}
	}
	return r
}
