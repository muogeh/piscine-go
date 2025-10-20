package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Get the raw program path/name from os.Args[0]
	if len(os.Args) == 0 {
		z01.PrintRune('\n')
		return
	}
	raw := os.Args[0]

	// Find last '/' and take the substring after it (manual basename)
	lastSlash := -1
	for i, r := range raw {
		if r == '/' {
			lastSlash = i
		}
	}

	var name string
	if lastSlash >= 0 && lastSlash+1 < len(raw) {
		name = raw[lastSlash+1:]
	} else {
		name = raw
	}

	// Print each rune using z01.PrintRune
	for _, r := range name {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
