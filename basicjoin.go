package piscine

func BasicJoin(elems []string) string {
	result := "" // Start with an empty string

	for _, word := range elems { // Loop through each element
		result += word // Concatenate each string to the result
	}
	return result // Return the final merged string
}
