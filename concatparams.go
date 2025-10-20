package piscine

import (
	"strings"
)

func ConcatParams(args []string) string {
	// Join the elements of args with a newline separator
	return strings.Join(args, "\n")
}
