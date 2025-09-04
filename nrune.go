package piscine

func NRune(s string, n int) rune {
	tab := []rune(s)
	if len(tab)-1 < n {
		return 0
	} else {
		return tab[n-1]
	}
}
