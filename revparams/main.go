package main

import (
	"os"

	"github.com/01-edu/z01"
)

func PrintStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func main() {
	for i := len(os.Args) - 1; i >= 1; i-- {
		PrintStr(os.Args[i])
	}
}
