package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	// Step 1: Convert nbr from baseFrom to base 10
	base10 := atoiBase(nbr, baseFrom)
	// Step 2: Convert base 10 number to baseTo
	return convertToBase(base10, baseTo)
}

// Convert a number string from baseFrom to base 10 integer
func atoiBase(nbr string, base string) int {
	baseLen := len(base)
	dict := make(map[rune]int)

	// Build a character -> value dictionary
	for i, r := range base {
		dict[r] = i
	}

	result := 0
	for _, r := range nbr {
		result = result*baseLen + dict[r]
	}

	return result
}

// Convert a base 10 integer to target base as string
