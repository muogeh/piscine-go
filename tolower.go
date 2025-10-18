package piscine

func ToLower(s string) string {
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
