package piscine

func LoafOfBread(str string) string {
	if len(str) == 0 {
		return "Invalid Output\n"
	}

	result := ""
	count := 0
	skipNext := false
	nonSpaceCount := 0

	// First, count non-space characters to check if we have at least 5
	for _, char := range str {
		if char != ' ' {
			nonSpaceCount++
		}
	}

	if nonSpaceCount < 5 {
		return "Invalid Output\n"
	}

	for i := 0; i < len(str); i++ {
		char := rune(str[i])

		if char == ' ' {
			continue // Skip spaces
		}

		if skipNext {
			skipNext = false
			continue
		}

		result += string(char)
		count++

		if count == 5 {
			result += " "
			count = 0
			skipNext = true
		}
	}

	// Remove trailing space if it exists and add newline
	if len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}
	result += "\n"

	return result
}
