package piscine

func DescendAppendRange(max, min int) []int {
	k := []int{}
	s := max - min
	for i := max; i < 0; i-- {
		k = append(k, s[max:min])
	}
	return k
}
