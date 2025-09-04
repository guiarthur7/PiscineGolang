package piscine

import "github.com/01-edu/z01"

func printDigitsAscending(n int) {
	if n == 0 {
		z01.PrintRune('0')
		z01.PrintRune('\n')
		return
	}
	tab := []int
	for n > 0 {
		d := n % 10
		tab[d]++
		n /= 10
	}
	for i := 0; i < 10; i++ {
		for tab[i] > 0 {
			z01.PrintRune(rune('0' + i))
			tab[i]--
		}
	}
	z01.PrintRune('\n')
}
