package piscine

func LastRune(s string) rune {
	runes := []rune(s)         // Convert string to rune
	return runes[len(runes)-1] // Return the last rune
}
