package piscine

func IterativeFactorial(nb int) int {
	k := 1
	if nb < 0 || nb > 31 {
		return 0
	} else if nb == 0 {
		return 1
	} else {
		for i := nb; i > 0; i-- {
			k = k * i
		}
	}
	return k
}
