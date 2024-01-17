package piscine

func ToLower(s string) string {
	var sk string
	for _, a := range s {
		if a >= 'A' && a <= 'Z' {
			sk += string(a + 32)
		} else {
			sk += string(a)
		}
	}
	return sk
}
