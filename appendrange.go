package piscine

func AppendRange(min, max int) []int {
	h := []int{}
	videslice := []int{}
	if min >= max {
		return videslice
	}

	for i := min - 1; i < max-1; i++ {
		if min < max {
			h = append(h, i+1)
		}
	}
	return h
}
