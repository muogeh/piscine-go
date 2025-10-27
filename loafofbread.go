package piscine

func LoafOfBread(str string) string {
	// Step 1: Remove spaces
	clean := ""
	for _, r := range str {
		if r != ' ' {
			clean += string(r)
		}
	}

	// Step 2: Check length
	if len(clean) < 5 {
		return "Invalid Output\n"
	}

	// Step 3: Build result
	result := ""
	i := 0
	for i+5 <= len(clean) {
		result += clean[i:i+5] + " "
		i += 6 // skip the 6th character
	}

	// Step 4: Trim trailing space and add newline
	if len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}
	return result + "\n"
}
