package piscine

func StrRev(s string) string {
	d := 0
	var n string
	for range s {
		d++
	}
	for i := d - 1; i >= 0; i-- {
		n = n + string(s[i])
	}
	return n
}
