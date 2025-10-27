package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:] // skip the program name

	for _, arg := range args {
		if arg == "01" || arg == "galaxy" || arg == "galaxy 01" {
			fmt.Println("Alert!!!")
			return
		}
	}
}
