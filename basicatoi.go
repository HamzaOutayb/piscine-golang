package main

import "fmt"

func BasicAtoi(str string) int {
	result := 0
	for _, digit := range str {
		// Convert the character to its numeric value
		digitValue := int(digit - '0')

		// Update the result by multiplying it by 10 and adding the digit value
		result = result*10 + digitValue
	}

	return result
}

func main() {
	fmt.Println(BasicAtoi("12345"))
	fmt.Println(BasicAtoi("0000000012345"))
	fmt.Println(BasicAtoi("000000"))
}
