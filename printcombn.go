package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	digits := []rune("0123456789") // The possible digits for the combinations

	// Helper function for recursion
	var generateComb func(start, depth int, comb []rune)

	generateComb = func(start, depth int, comb []rune) {
		// If we have formed a combination of length n, print it
		if depth == n {
			for i := 0; i < n; i++ {
				z01.PrintRune(comb[i]) // Print each rune (digit)
			}
			if start != 10-n { // If it's not the last combination, print a comma and space
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
			return
		}

		// Loop through possible digits starting from 'start' index
		for i := start; i < 10; i++ {
			comb[depth] = digits[i]
			generateComb(i+1, depth+1, comb) // Recurse for the next depth
		}
	}

	// Initialize an array to store the current combination
	comb := make([]rune, n)
	generateComb(0, 0, comb) // Start recursion from index 0 and depth 0
}
