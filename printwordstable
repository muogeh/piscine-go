package piscine

func SplitWhiteSpaces(s string) []string {
	var result []string
	word := ""
	for i := 0; i < len(s); i++ {
		// Check if the current character is a whitespace (space, tab, newline)
		if s[i] == ' ' || s[i] == '\t' || s[i] == '\n' {
			// If there is a word being built, add it to the result
			if len(word) > 0 {
				result = append(result, word)
				word = "" // Reset the word for the next one
			}
		} else {
			// If the current character is not a delimiter, append it to the word
			word += string(s[i])
		}
	}

	// If there is a word left after the loop, add it to the result
	if len(word) > 0 {
		result = append(result, word)
	}

	return result
}
