package piscine

func AlphaCount(s string) int {
	count := 0

	for _, c := range s { // Iterate through each character (rune)
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
			count++ // If it's a letter, increment count
		}
	}
	return count
}
