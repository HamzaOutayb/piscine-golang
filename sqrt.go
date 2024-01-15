package piscine

func Sqrt(nb int) int {
	for i := 0; i*i0 <= nb; i++ {
		i = i * i
		if i == nb {
			return nb
		} else {
			return 0
		}
	}
	return 0
}
