package piscine

func Compact(ptr *[]string) int {
	m := []string{}
	for _, v := range *ptr {
		if v != "" {
			m = append(m, v)
		}
	}
	return len(m)
}
