package piscine

func IterativeFactorial(nb int) int {
	// Check for invalid input or overflow
	if nb < 0 || nb > 20 { // Factorial values exceed int limits after 20!
		return 0
	}

	result := 1
	for i := 1; i <= nb; i++ {
		result *= i
	}
	return result
}
