package piscine

func LastRune(s string) rune {
	tab := []rune(s)
	cpt := len(tab) - 1
	return tab[cpt]
}
