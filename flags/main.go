package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 || contains(args, "--help") || contains(args, "-h") {
		printHelp()
		return
	}

	insertStr := ""
	orderFlag := false
	mainStr := ""

	for _, arg := range args {
		if strings.HasPrefix(arg, "--insert=") {
			insertStr = strings.TrimPrefix(arg, "--insert=")
		} else if strings.HasPrefix(arg, "-i=") {
			insertStr = strings.TrimPrefix(arg, "-i=")
		} else if arg == "--order" || arg == "-o" {
			orderFlag = true
		} else {
			mainStr = arg
		}
	}

	// Combine mainStr + insertStr
	result := mainStr + insertStr

	// Order if --order or -o was used
	if orderFlag {
		result = sortString(result)
	}

	// Print final result (with z01)
	for _, r := range result {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func printHelp() {
	fmt.Println("--insert")
	fmt.Println("  -i")
	fmt.Println("         This flag inserts the string into the string passed as argument.")
	fmt.Println("--order")
	fmt.Println("  -o")
	fmt.Println("         This flag will behave like a boolean, if it is called it will order the argument.")
}

func sortString(s string) string {
	runes := []rune(s)
	sort.Slice(runes, func(i, j int) bool {
		return runes[i] < runes[j]
	})
	return string(runes)
}

func contains(slice []string, val string) bool {
	for _, v := range slice {
		if v == val {
			return true
		}
	}
	return false
}
