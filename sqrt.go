package piscine

func Sqrt(nb int) int {
	for i := 1; i*i <= nb; i++ {
		i = i * i
		if i == nb {
			return nb
		} else {
			return 0
		}
	}
	return 0
}
