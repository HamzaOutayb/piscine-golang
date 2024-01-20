package piscine

func ConcatParams(args []string) string {
	var m string
	for i := 0; i < len(args); i++ {
		m += string(args[i])
		if i != len(args)-1 {
			m += string('\n')
		}
	}
	return m
}
