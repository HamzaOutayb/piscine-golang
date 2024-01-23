package main

func CountIf(f func(string) bool, tab []string) int {
	for i := 0; i < len(a); i++ {
		if f(a[i]) > 0 {
			return i
		}
	}
}
