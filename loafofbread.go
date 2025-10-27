package piscine

func LoafOfBread(str string) string {
	count := 0
	result := ""
	skipping := false

	for _, r := range str {
		if r == ' ' {
			continue // ignore spaces for counting
		}
		if skipping {
			skipping = false
			continue // skip the 6th non-space character
		}
		result += string(r)
		count++
		if count == 5 {
			result += " "
			count = 0
			skipping = true
		}
	}

	// If fewer than 5 non-space characters were ever collected
	if len(result) == 0 {
		return "Invalid Output\n"
	}

	// Trim trailing space and add newline
	if result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}
	return result + "\n"
}
ss