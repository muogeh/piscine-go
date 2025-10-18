package piscine

func ToUpper(s string) string {
	result := ""

	for _, c := range s { // Loop through each rune
		if c >= 'a' && c <= 'z' { // If lowercase, convert to uppercase
			result += string(c - ('a' - 'A'))
		} else {
			result += string(c) // Otherwise, keep as is
		}
	}
	return result // Return the string
}
