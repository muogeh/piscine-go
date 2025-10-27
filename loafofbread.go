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
			continue // skip the 6th character
		}
		result += string(r)
		count++
		if count == 5 {
			result += " "
			count = 0
			skipping = true
		}
	}

	if count == 0 && len(result) > 0 {
		return result[:len(result)-1] + "\n" // remove trailing space
	}
	if count < 5 && len(result) < 5 {
		return "Invalid Output\n"
	}
	return result + "\n"
}
