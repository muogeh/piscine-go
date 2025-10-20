package main

import (
	"os"
	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}

	upper := false
	if len(args) > 0 && args[0] == "--upper" {
		upper = true
		args = args[1:]
	}

	for _, arg := range args {
		n := atoi(arg)
		if n >= 1 && n <= 26 {
			r := rune('a' + n - 1)
			if upper {
				r = rune('A' + n - 1)
			}
			z01.PrintRune(r)
		} else {
			z01.PrintRune(' ')
		}
	}
	z01.PrintRune('\n')
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		if r <
