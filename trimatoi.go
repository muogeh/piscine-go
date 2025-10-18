package piscine

func TrimAtoi(s string) int {
	num := 0
	negative := false

	// Loop through the string, extracting digits.
	for _, c := range s {
		if c == '-' && num == 0 { // If '-' appears before any number, set flag
			negative = true
		} else if c >= '0' && c <= '9' { // If digit, add it to num
			num = num*10 + int(c-'0')
		}
	}

	if negative {
		return -num
	}
	return num
}
