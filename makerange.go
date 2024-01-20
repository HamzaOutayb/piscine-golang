package piscine

import "fmt"

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	m := max - min
	k := make([]int, m)
	for i := 0; i < m; i++ {
		k[i] = min + i
	}
	return k
}

func main() {
	fmt.Println(MakeRange(5, 10))
	fmt.Println(MakeRange(10, 5))
}
