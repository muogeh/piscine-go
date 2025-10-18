package piscine

func Index(s string, toFind string) int {
	if toFind == "" {
		return 0 // Edge case: if toFind is empty, return -1
	}

	for i := 0; i <= len(s)-len(toFind); i++ {
		if s[i:i+len(toFind)] == toFind {
			return i // Found the match, return index
		}
	}
	return -1 // Not found
}
