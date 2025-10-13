package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	if n <= 0 {
		return
	}

	current := make([]rune, n)
	generateCombinations(current, 0, '0', n)
	z01.PrintRune('\n')
}

func generateCombinations(current []rune, pos int, start rune, n int) {
	if pos == n {
		// Print the current combination
		for i := 0; i < n; i++ {
			z01.PrintRune(current[i])
		}

		// Check if this is NOT the last combination
		// Last combination is when all digits are at their maximum
		// For position i, maximum digit is '9' - (n - 1 - i)
		isLast := true
		for i := 0; i < n; i++ {
			if current[i] != '9'-rune(n-1-i) {
				isLast = false
				break
			}
		}

		if !isLast {
			z01.PrintRune(',')
			z01.PrintRune(' ')
		}
		return
	}

	// The maximum digit for this position
	maxDigit := '9' - rune(n-1-pos)

	for digit := start; digit <= maxDigit; digit++ {
		current[pos] = digit
		generateCombinations(current, pos+1, digit+1, n)
	}
}
