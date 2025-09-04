package piscine

import "github.com/01-edu/z01.PrintRune"

func AlphaCount (s string) int {
	ch := []rune(s)
	cpt := 0
	for _, i := range ch {
		if ch >= 65 && ch <= 90 || ch >= 97 && ch <= 122 {
			cpt += 1
		}
	}
}
