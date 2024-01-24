package piscine

func StringToIntSlice(str string) []int {
	var m []int
	for _, v := range str {
		m = append(m, int(v))
	}
	return m
}
