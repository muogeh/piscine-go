package piscine

import (
	"fmt"

	"github.com/01-edu/z01"
)

func DealAPackOfCards(deck []int) {
	for i := 0; i < 4; i++ {
		// Print "Player X: "
		fmt.Printf("Player %d: ", i+1)

		// Print 3 cards for each player
		for j := 0; j < 3; j++ {
			card := deck[i*3+j]
			fmt.Printf("%d", card)
			if j < 2 {
				fmt.Printf(", ")
			}
		}

		// Print newline using z01.PrintRune
		z01.PrintRune('\n')
	}
}
