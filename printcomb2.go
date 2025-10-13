package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	for a := 0; a <= 98; a++ {
		for b := a + 1; b <= 99; b++ {
			// Print first number (two digits)
			z01.PrintRune('0' + rune(a/10))
			z01.PrintRune('0' + rune(a%10))

			z01.PrintRune(' ')

			// Print second number (two digits)
			z01.PrintRune('0' + rune(b/10))
			z01.PrintRune('0' + rune(b%10))

			// Don't print comma and space after the last combination (98 99)
			if a != 98 || b != 99 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
	z01.PrintRune('\n')
}
