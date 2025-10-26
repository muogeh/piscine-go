package main

import "os"

func main() {
	if len(os.Args) != 4 {
		return
	}

	a := Atoi(os.Args[1])
	b := Atoi(os.Args[3])
	op := os.Args[2]

	if os.Args[1] == "" || os.Args[3] == "" {
		return
	}

	if op == "+" {
		PrintNbr(a + b)
	} else if op == "-" {
		PrintNbr(a - b)
	} else if op == "*" {
		PrintNbr(a * b)
	} else if op == "/" {
		if b == 0 {
			PrintStr("No division by 0\n")
			return
		}
		PrintNbr(a / b)
	} else if op == "%" {
		if b == 0 {
			PrintStr("No modulo by 0\n")
			return
		}
		PrintNbr(a % b)
	}
}

// Atoi converts string to int (custom version)
func Atoi(s string) int {
	sign := 1
	result := 0
	i := 0

	if len(s) > 0 && s[0] == '-' {
		sign = -1
		i++
	}

	for ; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		result = result*10 + int(s[i]-'0')
	}

	return result * sign
}

// PrintNbr prints an integer
func PrintNbr(n int) {
	if n == 0 {
		PrintChar('0')
		PrintChar('\n')
		return
	}

	if n < 0 {
		PrintChar('-')
		n = -n
	}

	digits := []int{}
	for n > 0 {
		digits = append(digits, n%10)
		n /= 10
	}

	for i := len(digits) - 1; i >= 0; i-- {
		PrintChar(rune(digits[i] + '0'))
	}
	PrintChar('\n')
}

// PrintStr prints a string
func PrintStr(s string) {
	for _, c := range s {
		PrintChar(c)
	}
}

// PrintChar prints a single character
func PrintChar(c rune) {
	os.Stdout.Write([]byte{byte(c)})
}
