package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	a := os.Args[0]
	dernierslash := 0
	for i, c := range a {
		if c == '/' {
			dernierslash = i
		}
	}
	for i, r := range a {
		if i > dernierslash {
			z01.PrintRune(r)
		}
	}
	z01.PrintRune('\n')
}
