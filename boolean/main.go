package main
import (
	"os"
import "github.com/01-edu/z01"
	"github.com/01-edu/z01"
)
func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
type point struct {
	a int
	b int
}
func even(nbr int) bool {
	if nbr%2 == 0 {
		return true
	} else {
		return false
	}
}
func isEven(nbr int) bool {
	if even(nbr) == true {
		return true
	} else {
		return false
	}
func setPoint(p *point) {
	p.a = 6 * 7
	p.b = 3 * 7
}
func main() {
	EvenMsg := "I have an even number of arguments"
	OddMsg := "I have an odd number of arguments"
	if len(os.Args) > 1 {
		lengthOfArg := len(os.Args[1:])
		if isEven(lengthOfArg) == true {
			printStr(EvenMsg)
		} else {
			printStr(OddMsg)
		}
	var p point
	setPoint(&p)
	output := []rune{
		120, 32, 61, 32, 52, 50, 44, 32, 121, 32, 61, 32, 50, 49, 10,
	}
	for _, k := range output {
		z01.PrintRune(k)
	}
}