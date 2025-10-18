package piscine

func IsLower(s string) bool {
	for _, c := range s {
		if c < 'a' || c > 'z' { // Loop through each rune in the string
			return false
		}
	}
	return true
}
