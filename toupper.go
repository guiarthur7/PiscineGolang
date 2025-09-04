package piscine

func ToUpper(s string) string {
	tab := []rune(s)
	for i, c := range tab {
		if c >= 'a' && c <= 'z' {
			tab[i] = c - 32
		}
	}
	return string(tab)
}
