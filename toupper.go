package piscine

func ToUpper(s string) string {
	st := ""
	for _, str := range s {
		if str >= 'a' && str <= 'z' {
			st += string(str - 32)
		} else {
			st += string(str)
		}
	}
	return st
}
