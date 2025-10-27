package piscine

func LoafOfBread(str string) string {
	// Step 1: Remove spaces for counting
	clean := ""
	for _, r := range str {
		if r != ' ' {
			clean += string(r)
		}
	}

	if len(clean) < 5 {
		return "Invalid Output\n"
	}

	result := ""
	count := 0
	skipped := 0

	for i := 0; i < len(str); i++ {
		r := str[i]
		if r == ' ' {
			continue
		}
		if count == 5 {
			// Skip next non-space character
			for skipped < len(str) {
				skipped++
				if str[skipped] != ' ' {
					break
				}
			}
			result += " "
			count = 0
			i = skipped - 1
			continue
		}
		result += string(r)
		count++
	}
	return result + "\n"
}
