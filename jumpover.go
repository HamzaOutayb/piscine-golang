package piscine

func JumpOver(str string) string {
	var m string
	for i := 2; i < len(str); i += 3 {
		m = m + string(str[i])
	}
	return m + "\n"
}
