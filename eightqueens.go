package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	board := [8]int{} // Array to store queen positions in each column
	solve(board, 0)   // // Start placing queens from column 0
}

// Recursive function to place queens column by column
func solve(board [8]int, col int) {
	if col == 8 { // If all columns are filled, print solution
		printSolution(board)
		return
	}

	for row := 1; row <= 8; row++ { // Try placing a queen in each row
		if isValid(board, col, row) { // Check if placement is valid
			board[col] = row    // Place queen
			solve(board, col+1) // Recursively place next queen
		}
	}
}

// Function to check if a queen can be placed at board[col] = row
func isValid(board [8]int, col, row int) bool {
	for prevCol := 0; prevCol < col; prevCol++ {
		prevRow := board[prevCol]
		if prevRow == row || abs(prevRow-row) == abs(prevCol-col) { // Check row and diagonal conflicts
			return false
		}
	}
	return true
}

// Function to print a valid board solution
func printSolution(board [8]int) {
	for i := 0; i < 8; i++ {
		z01.PrintRune(rune(board[i] + '0')) // Convert int to rune and print
	}
	z01.PrintRune('\n') // Print newline
}

// Utility function to compute absolute difference
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
