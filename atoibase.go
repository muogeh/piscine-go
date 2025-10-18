package piscine

func Atoi(s string) int {
	if len(s) == 0 {
		return 0 // Empty string returns 0
	}

	sign := 1
	startIndex := 0

	// Check for a sign at the beginning
	if s[0] == '-' {
		sign = -1
		startIndex = 1
	} else if s[0] == '+' {
		startIndex = 1
	}

	result := 0
	for _, char := range s[startIndex:] { // Iterate through the remaining characters
		if char < '0' || char > '9' { // If character is not a digit, return 0
			return 0
		}
		result = result*10 + int(char-'0') // Convert character to number and build integer
	}

	return result * sign // Apply the sign
}
