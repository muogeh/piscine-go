package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	aStr := os.Args[1]
	op := os.Args[2]
	bStr := os.Args[3]

	a, errA := strconv.ParseInt(aStr, 10, 64)
	b, errB := strconv.ParseInt(bStr, 10, 64)

	if errA != nil || errB != nil {
		return
	}

	switch op {
	case "+":
		result := a + b
		if (a > 0 && b > 0 && result < 0) || (a < 0 && b < 0 && result > 0) {
			return
		}
		fmt.Println(result)
	case "-":
		result := a - b
		if (a > 0 && b < 0 && result < 0) || (a < 0 && b > 0 && result > 0) {
			return
		}
		fmt.Println(result)
	case "*":
		result := a * b
		if b != 0 && result/b != a {
			return
		}
		fmt.Println(result)
	case "/":
		if b == 0 {
			fmt.Println("No division by 0")
			return
		}
		fmt.Println(a / b)
	case "%":
		if b == 0 {
			fmt.Println("No modulo by 0")
			return
		}
		fmt.Println(a % b)
	default:
		return
	}
}
