package piscine

func IsUpper(s string) bool {
	for _, c := range s { // Loop through each rune in the string
		if c < 'A' || c > 'Z' { // If any character is outside uppercase range
			return false
		}
	}
	return true
}
