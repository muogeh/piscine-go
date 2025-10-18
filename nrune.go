package piscine

func NRune(s string, n int) rune {
	runes := []rune(s) // Convert the string to rune

	if n > 0 && n <= len(runes) { // Check if n is within the valid range
		return runes[n-1] // Return the n-th rune
	}

	return 0 // Return zero for invalid indices
}
