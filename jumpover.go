package piscine

import "github.com/01-edu/z01"

func JumpOver(str string) string {
	if len(str) < 3 {
		z01.PrintRune('\n')
		return "\n"
	}

	result := ""
	for i := 2; i < len(str); i += 3 {
		z01.PrintRune(rune(str[i]))
		result += string(str[i])
	}
	z01.PrintRune('\n')
	return result + "\n"
}
