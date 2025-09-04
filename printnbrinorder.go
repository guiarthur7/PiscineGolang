package piscine

import "github.com/01-edu/z01"

func printDigitsAscending(n int) {
	if n == 0 {
		z01.PrintRune('0')
		z01.PrintRune('\n')
		return
	}
	var digits []int
	for n > 0 {
		d := n % 10
		digits = append(digits, d)
		n /= 10
	}
	for i := 0; i < len(digits)-1; i++ {
		for j := 0; j < len(digits)-i-1; j++ {
			if digits[j] > digits[j+1] {
				digits[j], digits[j+1] = digits[j+1], digits[j]
			}
		}
	}
	for _, digit := range digits {
		z01.PrintRune(rune('0' + digit))
	}
	z01.PrintRune('\n')
}
