package main

func RockAndRoll(n int) string {
	R := ""
	if n/2 == 0 {
		R = "rock\n"
	} else if n/3 == 0 {
		r = "roll\n"
	} else if n/2 && n/3 == 0 {
		r = "rock and roll\n"
	} else if n < 0 {
		r = "error: number is negative\n"
		return r
	} else {
		r = "error: non divisible\n"
		return r
	}
	return r
}
