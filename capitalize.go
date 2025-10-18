package piscine

func Capitalize(s string) string {
	s = ToLowerinline(s) // Convert entire string to lowercase first
	result := []rune(s)
	newWord := true

	for i, c := range result {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') { // Alphanumeric characters
			if newWord && c >= 'a' && c <= 'z' { // Capitalize only letters
				result[i] = c - ('a' - 'A') // Convert to uppercase
			}
			newWord = false // We're inside a word
		} else {
			newWord = true // Non-alphanumeric marks the start of a new word
		}
	}
	return string(result)
}

func ToLowerinline(s string) string {
	result := ""

	for _, c := range s { // Loop through each rune
		if c >= 'A' && c <= 'Z' { // If uppercase, convert to lowercase
			result += string(c + ('a' - 'A'))
		} else {
			result += string(c) // Otherwise, keep as is
		}
	}
	return result // Return the string
}
