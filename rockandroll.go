package piscine

func RockAndRoll(n int) string {
	r := ""
	if n%2 == 0 && n%3 == 0 {
		r = "rock and roll\n"
	} else if n < 0 {
		r = "error: number is negative\n"
	} else if n%3 == 0 {
		r = "roll\n"
	} else if n%2 == 0 {
		r = "rock\n"
	} else {
		r = "error: non divisible\n"
	}
	return r
}
