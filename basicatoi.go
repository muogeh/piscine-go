func BasicAtoi(s string) int {
	result := 0

	for _, char := range s {
		// Convert character to digit
		digit := int(char - '0')

		// Shift current result left by one decimal place and add new digit
		result = result*10 + digit
	}

	return result
}
