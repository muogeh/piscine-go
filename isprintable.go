package piscine

func IsPrintable(s string) bool {
	for _, c := range s { // Loop through each character
		if c < 32 || c > 126 { // Check if character is outside printable range
			return false
		}
	}
	return true // All characters are printable
}
