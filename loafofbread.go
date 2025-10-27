package piscine

func LoafOfBread(str string) string {
	// Remove spaces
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
	for i := 0; i < len(clean); i++ {
		if count == 5 {
			result += " "
			count = 0
			i++ // skip the next character
			if i >= len(clean) {
				break
			}
		}
		result += string(clean[i])
		count++
	}
	return result + "\n"
}
