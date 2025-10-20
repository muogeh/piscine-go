package piscine

func AppendRange(min, max int) []int {
	// Return nil slice if min is greater than or equal to max
	if min >= max {
		return nil
	}

	var result []int
	for i := min; i < max; i++ {
		result = append(result, i)
	}

	return result
}
