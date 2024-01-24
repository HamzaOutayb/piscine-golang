package piscine

func Join(strs []string, sep string) string {
	var m string
	for i := 0; i < len(strs); i++ {
		if i == len(strs)-1 {
			m = m + string(strs[i])
		} else {
			m = m + string(strs[i])
			m = m + sep
		}
	}
	return m
}
