package piscine

func Sqrt(nb int) int {
	k := 0
	for i := 1; i*i <= nb; i++ {
		k = i * i
		if k == nb {
			return nb
		} else {
			return 0
		}
	}
	return 0
}
