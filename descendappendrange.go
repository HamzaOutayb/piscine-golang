package piscine

func DescendAppendRange(max, min int) []int {
	k := []int{}
	s := max - min
	for i := max; i > min; i-- {
		k = append(k, s)
	}
	return k
}
