package main

import (
	"fmt"
	"os"
)

func main() {
	r := os.Args[1:]
	for i := 0; i < len(r); i++ {
		if r[i] == "01" || r[i] == "galaxy" || r[i] == "galaxy 01" {
			fmt.Println("Alert!!!")
			return
		}
	}
}
