package piscine

func SplitWhiteSpaces(s string) []string {
	b := []string{}
	m := ""
	for i, a := range s {
		if a != ' ' && a != '\n' && a != '\t' {
			m += string(a)
		} else {
			if m != "" {
				b = append(b, m)
				m = ""
			}
		}
		if m != "" && i == len(s)-1 {
			b = append(b, m)
		}
	}

	return b
}
