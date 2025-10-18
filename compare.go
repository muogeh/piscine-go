package piscine

func Compare(a, b string) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] < b[i] {
			return -1 // 'a' comes before 'b'
		} else if a[i] > b[i] {
			return 1 // 'a' comes after 'b'
		}
	}

	// If all characters matched, compare string lengths
	if len(a) < len(b) {
		return -1 // `a` is shorter, so `b` is greater
	} else if len(a) > len(b) {
		return 1 // `a` is longer, so it's greater
	}

	return 0 // Both strings are identical
}
