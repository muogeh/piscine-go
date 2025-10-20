package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Start from index 1 to skip the program name itself
	for i := 1; i < len(os.Args); i++ {
		// Get the current argument
		arg := os.Args[i]
		// Print each rune (character) of the argument
		for _, r := range arg {
			z01.PrintRune(r)
		}
		// Print a newline after each argument
		z01.PrintRune('\n')
	}
}
