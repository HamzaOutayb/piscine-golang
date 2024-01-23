package main

import (
	"fmt"
	"os"
)

func main() {
	_, err := os.Open("quest8.txt")
	if err != nil {
		fmt.Println("ereur")
		return
	}

	if len(os.Args) < 2 {
		fmt.Println("File name missing")
		return
	} else if len(os.Args) > 2 {
		fmt.Println("Too many arguments")
	} else {
		fmt.Println("Almost there!!")
	}
}
