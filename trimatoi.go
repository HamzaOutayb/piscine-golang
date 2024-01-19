package piscine

func TrimAtoi(s string) int {
	result := 0
	sign := 1
	for i, a := range s {
		if i == 0 && a == '-' || a == '+' {
			if a == '-' {
				sign = -1
			}
		} else if a == '-' && result == 0 && i > 0 {
			sign = -1
		}
		if a < '0' || a > '9' {
			continue
		}
		m := a - '0'
		result = result*10 + int(m)
	}
	return result * sign
}
