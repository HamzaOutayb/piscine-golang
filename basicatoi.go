package piscine

import "fmt"

func BasicAtoi(s string) int {

result := 0

for i := 0; i < len(s); i++{

	if (s[i] < '0' || '9' < s[i]){
		return 0
	} else {
		return result
	  }
}

