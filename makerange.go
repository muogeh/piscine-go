package piscine

func MakeRange(min, max int) []int {
	// If min is greater than or equal to max, return nil slice
	if min >= max {
		return nil
	}

	// Calculate the length of the slice
	length := max - min
	// Create a slice with the calculated length
	result := []int{}

	// Populate the slice with values between min and max (excluding max)
	for i := min; i < max; i++ {
		result = append(result, i)
	}

	return result
}
