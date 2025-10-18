package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	// Validate the base
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	// If nbr is 0, print the first character of the base
	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	// Handle negative numbers
	isNegative := nbr < 0
	if isNegative {
		z01.PrintRune('-') // Print the negative sign
	}

	// Convert to positive using uint64 to avoid overflow
	var unsignedNbr uint64
	if isNegative {
		if nbr == -9223372036854775808 { // Handle int64 min
			unsignedNbr = 9223372036854775808
		} else {
			unsignedNbr = uint64(-nbr)
		}
	} else {
		unsignedNbr = uint64(nbr)
	}

	// Convert to the given base
	baseLen := len(base)
	digits := []rune{} // Store digits in reverse order

	for unsignedNbr > 0 {
		remainder := unsignedNbr % uint64(baseLen)
		digits = append(digits, rune(base[remainder]))
		unsignedNbr /= uint64(baseLen)
	}

	// Print digits in reverse order (from most significant to least significant)
	for i := len(digits) - 1; i >= 0; i-- {
		z01.PrintRune(digits[i])
	}
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	seen := make(map[rune]bool) // Track characters
	for _, c := range base {
		if c == '+' || c == '-' || seen[c] {
			return false
		}
		seen[c] = true
	}
	return true
}
