package piscine

func RecursiveFactorial(nb int) int {
	// Check for invalid input or overflow
	if nb < 0 || nb > 20 {
		return 0
	}
	// Base case: factorial(0) = 1 and factorial(1) = 1
	if nb == 0 || nb == 1 {
		return 1
	}
	// Recursive case: nb * factorial(nb - 1)
	return nb * RecursiveFactorial(nb-1)
}
