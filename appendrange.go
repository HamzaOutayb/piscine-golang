package piscine

func AppendRange(min, max int) []int {
	h := []int{}
	if min >= max {
		return nil
	}

	for i := min - 1; i < max-1; i++ {
		if min < max {
			h = append(h, i+1)
		}
	}
	return h
}
