package piscine

func LastRune(s string) rune {
	tab := []rune(s)
	cpt := len(tab)
	return tab[cpt]
}
