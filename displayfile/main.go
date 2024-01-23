package main

import (
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("quest8.txt")
	if err != nil {
		fmt.Println("h")
	}
	if len(os.Args) < 2 {
		fmt.Println("File name missing")
		return
	} else if len(os.Args) > 2 {
		fmt.Println("Too many arguments")
		return
	} else {
		arr := make([]byte, 21)
		file.Read(arr)
		fmt.Println(string(arr))
		file.Close()
	}
}
