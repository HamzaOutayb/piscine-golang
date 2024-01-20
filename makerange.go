package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	m := max - min
	k := make([]int, m)
	for i := 0; i < m; i++ {
		k[i] = min + i
	}
	return k
}
