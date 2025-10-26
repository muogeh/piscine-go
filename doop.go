package main

import (
	"os"
)

func atoi(s string) (int64, bool) {
	var n int64
	sign := int64(1)

	if len(s) == 0 {
		return 0, false
	}

	if s[0] == '-' {
		sign = -1
		s = s[1:]
	} else if s[0] == '+' {
		s = s[1:]
	}

	if len(s) == 0 {
		return 0, false
	}

	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
		if n*sign > 9223372036854775807 || n*sign < -9223372036854775808 {
			return 0, false
		}
	}

	return n * sign, true
}

func printInt(n int64) {
	if n == 0 {
		os.Stdout.WriteString("0\n")
		return
	}
	var buf [20]byte
	i := len(buf)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	os.Stdout.Write(buf[i:])
	os.Stdout.WriteString("\n")
}

func main() {
	if len(os.Args) != 4 {
		return
	}

	a, ok1 := atoi(os.Args[1])
	op := os.Args[2]
	b, ok2 := atoi(os.Args[3])

	if !ok1 || !ok2 {
		return
	}

	var result int64
	switch op {
	case "+":
		result = a + b
		if (b > 0 && result < a) || (b < 0 && result > a) {
			return
		}
	case "-":
		result = a - b
		if (b < 0 && result < a) || (b > 0 && result > a) {
			return
		}
	case "*":
		if a != 0 && (a*b)/a != b {
			return
		}
		result = a * b
	case "/":
		if b == 0 {
			os.Stdout.WriteString("No division by 0\n")
			return
		}
		result = a / b
	case "%":
		if b == 0 {
			os.Stdout.WriteString("No modulo by 0\n")
			return
		}
		result = a % b
	default:
		return
	}

	printInt(result)
}
