package piscine

import "github.com/01-edu/z01"

// PrintWordsTables receives a string slice and prints each element on a new line
func PrintWordsTables(a []string) {
	for _, word := range a {
		for _, char := range word {
			z01.PrintRune(char) // Print each character of the word
		}
		z01.PrintRune('\n') // Print a new line after each word
	}
}
