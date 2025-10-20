package piscine

func ConcatParams(args []string) string {
	// Initialize an empty result string
	result := ""

	// Loop through each argument in the slice
	for i, arg := range args {
		// If it's not the first element, add a newline before appending
		if i > 0 {
			result += "\n"
		}
		// Append the current argument to the result
		result += arg
	}

	return result
}
