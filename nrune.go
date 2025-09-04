package piscine

func NRune(s string, n int) rune {
	tab := []rune(s)
	if len(tab) < n || n <= 0 {
		return 0
	} else {
		return tab[n-1]
	}
}
