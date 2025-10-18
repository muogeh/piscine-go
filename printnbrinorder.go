package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	// Step 1: Extract digits
	digits := []rune{}
	for n > 0 {
		digits = append(digits, rune(n%10+'0')) // Convert to rune
		n /= 10
	}

	// Step 2: Sort digits in ascending order (Simple Selection Sort)
	for i := 0; i < len(digits); i++ {
		for j := i + 1; j < len(digits); j++ {
			if digits[i] > digits[j] {
				digits[i], digits[j] = digits[j], digits[i]
			}
		}
	}

	// Step 3: Print sorted digits
	for _, d := range digits {
		z01.PrintRune(d)
	}
}
